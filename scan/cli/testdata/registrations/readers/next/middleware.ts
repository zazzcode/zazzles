import { NextResponse } from "next/server";

export function middleware(request) {
  if (!request.cookies.get("t")) return NextResponse.redirect(new URL("/login", request.url));
  return NextResponse.next();
}

export const config = { matcher: ["/api/admin/:path*"] };
