import { guarded } from '../../../lib/guarded';

export const GET = guarded(async () => {
  return Response.json({ up: true });
});

export async function POST() {
  return Response.json({ up: true });
}
