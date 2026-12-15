'use client';

import {
  Bounds,
  Environment,
  OrbitControls,
  useGLTF,
  useProgress
} from '@react-three/drei';
import { Canvas } from '@react-three/fiber';
import { Component, Suspense, useState, type ReactNode } from 'react';

const backgrounds = [
  { label: 'Dark', value: '#18181b' },
  { label: 'Light', value: '#e4e4e7' },
  { label: 'Grey', value: '#737373' },
];

function Model({ url }: { url: string }) {
  const { scene } = useGLTF(url);

  return <primitive object={scene} />;
}

function LoadingOverlay() {
  const { active, progress } = useProgress()
  if (!active) return null;

  return (
    <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
      <p className="text-sm text-muted-foreground">
        Loading model... {progress.toFixed(0)}%
      </p>
    </div>
  );
}

class ViewerErrorBoundary extends Component<
  { children: ReactNode; fallback: ReactNode },
  { failed: boolean }
> {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  componentDidCatch(error: Error) {
    console.error('Failed to load 3D model:', error);
  }

  render() {
    return this.state.failed ? this.props.fallback : this.props.children;
  }
}

export function ModelViewer({ url }: { url: string }) {
  const [background, setBackground] = useState(backgrounds[0].value);
  const [retry, setRetry] = useState(0);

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
            className="rounded-md border px-3 py-1.5 text-xs transition-colors hover:bg-accent aria-pressed:bg-accent"
          >
            {item.label}
          </button>
        ))}
      </div>

      <ViewerErrorBoundary
        key={`${url}-${retry}`}
        fallback={
          <div className="flex h-120 flex-col items-center justify-center gap-3 rounded-lg border bg-muted">
            <p className="text-sm text-muted-foreground">
              Unable to load this 3D model.
            </p>
            <button
              type="button"
              onClick={() => setRetry((value) => value + 1)}
              className="rounded-md border px-3 py-2 text-sm hover:bg-accent"
            >
              Try again
            </button>
          </div>
        }
      >
        <div className="h-120 overflow-hidden rounded-lg border">
          <Canvas
            key={retry}
            camera={{ position: [0, 0, 5], fov: 45 }}
            dpr={[1, 2]}
            gl={{ antialias: true }}
          >
            <color attach="background" args={[background]} />

            <ambientLight intensity={0.5} />
            <directionalLight position={[5, 5, 5]} intensity={2} />

            <Suspense fallback={null}>
              <Environment preset="city" />
              <Bounds fit clip observe margin={1.2}>
                <Model url={url} />
              </Bounds>
            </Suspense>

            <OrbitControls
              makeDefault
              enableDamping
              dampingFactor={0.08}
            />
          </Canvas>

          <LoadingOverlay />
        </div>
      </ViewerErrorBoundary>
    </div>
  );
}
