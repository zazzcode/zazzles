import { rateLimit } from "./auth";

export function install(app: any) {
  app.attach(rateLimit);
}
