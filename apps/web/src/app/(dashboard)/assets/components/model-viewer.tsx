"use client";

import { Bounds, Environment, OrbitControls, useGLTF } from "@react-three/drei";
import { Canvas, useThree } from "@react-three/fiber";
import {
  Component,
  ReactNode,
  Suspense,
  useEffect,
  useRef,
  useState,
} from "react";
import * as THREE from "three";
import { uploadThumbnail } from "../actions";

const backgrounds = [
  { label: "Dark", value: "#18181b" },
  { label: "Light", value: "#e4e4e7" },
  { label: "Grey", value: "#737373" },
];

const MAX_DIM = 1024;
const MAX_BYTES = 2 * 1024 * 1024; // 2 MiB

function fitCameraToObject(
  object: THREE.Object3D,
  sourceCamera: THREE.Camera,
  targetAspect: number,
  margin = 1.25,
): THREE.PerspectiveCamera {
  object.updateWorldMatrix(true, true);
  const box = new THREE.Box3().setFromObject(object);

  const cam =
    sourceCamera instanceof THREE.PerspectiveCamera
      ? (sourceCamera.clone() as THREE.PerspectiveCamera)
      : new THREE.PerspectiveCamera(45, targetAspect, 0.1, 1000);

  cam.aspect = targetAspect;

  if (box.isEmpty()) {
    cam.position.set(0, 0, 5);
    cam.lookAt(0, 0, 0);
    cam.updateProjectionMatrix();
    return cam;
  }

  const size = box.getSize(new THREE.Vector3());
  const center = box.getCenter(new THREE.Vector3());
  const maxDim = Math.max(size.x, size.y, size.z, 1e-3);

  const fovRad = THREE.MathUtils.degToRad(cam.fov);
  const fitHeightDist = size.y / 2 / Math.tan(fovRad / 2);
  const fitWidthDist =
    size.x / 2 / Math.tan(fovRad / 2) / Math.max(targetAspect, 1e-3);
  const distance = Math.max(fitHeightDist, fitWidthDist, maxDim * 0.5) * margin;

  // Isometric-ish 3/4 framing so depth bounds are visible
  const dir = new THREE.Vector3(1, 0.75, 1.25).normalize();
  cam.position.copy(center).addScaledVector(dir, distance);

  const radius = size.length() * 0.5;
  cam.near = Math.max(distance - radius * 3, maxDim * 0.001);
  cam.far = Math.max(distance + radius * 3, cam.near + 10);
  cam.lookAt(center);
  cam.updateProjectionMatrix();
  cam.updateMatrixWorld();

  return cam;
}

function canvasToBlob(
  canvas: HTMLCanvasElement,
  type: string,
  quality: number,
) {
  return new Promise<Blob | null>((resolve) => {
    canvas.toBlob((blob) => resolve(blob), type, quality);
  });
}

async function encodeWebpWithinLimits(
  sourceCanvas: HTMLCanvasElement,
  targetWidth: number,
  targetHeight: number,
): Promise<Blob | null> {
  let w = Math.max(1, Math.min(MAX_DIM, Math.round(targetWidth)));
  let h = Math.max(1, Math.min(MAX_DIM, Math.round(targetHeight)));

  const dst = document.createElement("canvas");
  const ctx = dst.getContext("2d");
  if (!ctx) return null;

  for (let scaleAttempt = 0; scaleAttempt < 3; scaleAttempt++) {
    dst.width = w;
    dst.height = h;
    ctx.clearRect(0, 0, w, h);
    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = "high";
    ctx.drawImage(sourceCanvas, 0, 0, w, h);

    for (const quality of [0.85, 0.7, 0.55]) {
      const blob = await canvasToBlob(dst, "image/webp", quality);
      if (!blob) return null;
      if (blob.type === "image/webp" && blob.size <= MAX_BYTES) {
        return blob;
      }
    }

    w = Math.max(1, Math.round(w * 0.75));
    h = Math.max(1, Math.round(h * 0.75));
  }

  return null;
}

/** Loads the model, frames its bounds, and captures one WebP thumbnail <= 1024px & 2 MiB. */
function Model({ url, assetID }: { url: string; assetID: string }) {
  const { scene } = useGLTF(url);
  const { gl, scene: rootScene, camera } = useThree();
  const captured = useRef(false);

  useEffect(() => {
    if (captured.current) return;

    let cancelled = false;
    let frame = 0;

    async function capture() {
      try {
        const res = await fetch(
          `/api/assets/${encodeURIComponent(assetID)}/thumbnail`,
          { method: "HEAD" },
        );

        if (cancelled || res.ok || res.status !== 404) return;

        // Wait two frames so Suspense/Bounds/Environment have mounted & updated matrices
        frame = requestAnimationFrame(() => {
          frame = requestAnimationFrame(async () => {
            if (cancelled) return;

            const src = gl.domElement;
            const srcAspect =
              src.width && src.height ? src.width / src.height : 1;

            // Compute output dimensions <= 1024 while preserving aspect ratio
            const scale = Math.min(
              1,
              MAX_DIM / Math.max(src.width || 1, src.height || 1),
            );
            const outW = Math.max(
              1,
              Math.round((src.width || MAX_DIM) * scale),
            );
            const outH = Math.max(
              1,
              Math.round((src.height || MAX_DIM) * scale),
            );

            const thumbCam = fitCameraToObject(
              scene,
              camera,
              outW / outH || srcAspect,
            );

            // Render once with the bounds-fitted camera, then restore live view
            const prevSize = gl.getSize(new THREE.Vector2());
            const prevPixelRatio = gl.getPixelRatio();

            gl.setPixelRatio(1);
            gl.setSize(outW, outH, false);
            gl.render(rootScene, thumbCam);

            const blob = await encodeWebpWithinLimits(
              gl.domElement,
              outW,
              outH,
            );

            gl.setPixelRatio(prevPixelRatio);
            gl.setSize(prevSize.x, prevSize.y, false);
            gl.render(rootScene, camera);

            if (!blob || cancelled) return;

            captured.current = true;
            const result = await uploadThumbnail(assetID, blob);
            if (result?.error) console.error(result.error);
          });
        });
      } catch (error) {
        console.error("Thumbnail check failed:", error);
      }
    }

    capture();

    return () => {
      cancelled = true;
      cancelAnimationFrame(frame);
    };
  }, [scene, gl, rootScene, camera, assetID]);

  return <primitive object={scene} />;
}

export function ModelViewer({
  url,
  assetID,
}: {
  url: string;
  assetID: string;
}) {
  const [background, setBackground] = useState(backgrounds[0].value);

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-end gap-2">
        <span className="mr-auto text-sm text-muted-foreground">
          Background
        </span>
        {backgrounds.map((item) => (
          <button
            key={item.value}
            type="button"
            onClick={() => setBackground(item.value)}
            aria-pressed={background === item.value}
            className="rounded-md border px-3 py-1.5 text-xs hover:bg-accent aria-pressed:bg-accent"
          >
            {item.label}
          </button>
        ))}
      </div>

      <ErrorBoundary>
        <div className="h-120 overflow-hidden rounded-lg border">
          <Canvas
            camera={{ position: [0, 0, 5], fov: 45 }}
            dpr={[1, 2]}
            gl={{ preserveDrawingBuffer: true }}
          >
            <color attach="background" args={[background]} />
            <ambientLight intensity={0.5} />
            <directionalLight position={[5, 5, 5]} intensity={2} />

            <Suspense fallback={null}>
              <Environment preset="city" />
              <Bounds fit clip observe margin={1.2}>
                <Model url={url} assetID={assetID} />
              </Bounds>
            </Suspense>

            <OrbitControls makeDefault enableDamping />
          </Canvas>
        </div>
      </ErrorBoundary>
    </div>
  );
}

class ErrorBoundary extends Component<{ children: ReactNode }> {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  componentDidCatch(error: Error) {
    console.error("Failed to load 3D model:", error);
  }

  render() {
    if (this.state.failed) {
      return (
        <div className="flex h-120 flex-col items-center justify-center gap-3 rounded-lg border bg-muted">
          <p className="text-sm text-muted-foreground">
            Unable to load this 3D model.
          </p>
          <button
            type="button"
            onClick={() => this.setState({ failed: false })}
            className="rounded-md border px-3 py-2 text-sm hover:bg-accent"
          >
            Try again
          </button>
        </div>
      );
    }

    return this.props.children;
  }
}
