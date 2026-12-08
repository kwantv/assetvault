import 'server-only';
import { cookies } from 'next/headers';

const BACKEND = process.env.GO_API_URL!;
const FRONTEND = process.env.APP_ORIGIN!;
const SESSION = 'assetvault_session';

// Server -> Go. Browser's cookie is NOT forwarded automatically.
export async function goFetch(path: string, init: RequestInit = {}) {
  const jar = await cookies();
  const method = init.method?.toUpperCase() ?? 'GET';

  return fetch(`${BACKEND}/api/v1${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...init.headers,
      cookie: jar.toString(),
      ...(['GET', 'HEAD', 'OPTIONS'].includes(method)
        ? {}
        : { Origin: FRONTEND }),
    },
    cache: 'no-store',
  });
}

// Go's Set-Cookie lands on Next.js, not the browser. Re-set it.

export async function forwardSetCookies(res: Response) {
  const jar = await cookies();

  for (const raw of res.headers.getSetCookie()) {
    const [pair, ...attrs] = raw.split(';');
    const i = pair.indexOf('=');

    if (i < 0) continue;

    const name = pair.slice(0, i).trim();
    const value = pair.slice(i + 1);

    const options: {
      httpOnly: boolean;
      secure: boolean;
      sameSite: 'lax';
      path: string;
      expires?: Date;
      maxAge?: number;
    } = {
      httpOnly: false,
      secure: false,
      sameSite: 'lax',
      path: '/',
    };

    for (const attr of attrs) {
      const [key, ...parts] = attr.trim().split('=');
      const value = parts.join('=');

      switch (key.toLowerCase()) {
        case 'httponly':
          options.httpOnly = true;
          break;
        case 'secure':
          options.secure = true;
          break;
        case 'path':
          options.path = value;
          break;
        case 'expires':
          options.expires = new Date(value);
          break;
        case 'max-age':
          options.maxAge = Number(value);
          break;
      }
    }

    jar.set(name, value, options);
  }
}

// JSON helper for reads.
export async function goJson<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await goFetch(path, init);
  if (!res.ok) throw new Error(`Go ${res.status} on ${path}`);
  return res.json();
}
