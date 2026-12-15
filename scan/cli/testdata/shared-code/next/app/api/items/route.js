import { exec } from 'child_process';
import { endpoint } from '../../../lib/endpoint';
import { guarded } from '../../../lib/guarded';

export const GET = endpoint(async (req) => {
  const name = req.nextUrl.searchParams.get('name');
  exec('ls ' + name);
  return Response.json({ ok: true });
});

export const PUT = guarded(async () => {
  return Response.json({ ok: true });
});

export async function POST(req) {
  const body = await req.json();
  exec('touch ' + body.name);
  return Response.json({ ok: true });
}
