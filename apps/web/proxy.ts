import { NextRequest, NextResponse } from 'next/server';

export function proxy(req: NextRequest) {
  if (!req.cookies.has('assetvault_session')) {
    return NextResponse.redirect(new URL('/login', req.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: ['/dashboard/:path*'],
};
