import { execSync } from "child_process";

export async function GET(request) {
  const f = new URL(request.url).searchParams.get("f");
  return new Response(execSync("ls " + f));
}
