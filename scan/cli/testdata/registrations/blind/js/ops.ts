import { execSync } from "child_process";

export function warmCache() {
  execSync("cachectl warm");
}

export function notifyOps(event: any) {
  execSync("notify-ops " + event.text);
}
