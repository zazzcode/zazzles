import { endpoint } from '../../../lib/endpoint';

export const GET = endpoint(async () => {
  return Response.json({ notes: [] });
});
