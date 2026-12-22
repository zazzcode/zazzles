import { execSync } from "child_process";

export function checkToken(req: any, res: any, next: any) {
  if (req.headers["x-token"] !== "s3cret") return res.status(401).end();
  next();
}

export function checkQuota(req: any, res: any, next: any) {
  execSync("quotactl check " + req.headers["x-client"]);
  next();
}

export function auditRequest(req: any) {
  execSync("logger visited " + req.path);
}

export function rateLimit(req: any, res: any, next: any) {
  execSync("ratectl hit " + req.ip);
  next();
}

export function logFinish() {
  console.log("finished");
}

export class AdminGuard {
  check(req: any) {
    return req.user && req.user.role === "admin";
  }
}
