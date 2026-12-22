import { execSync } from "child_process";
import { Guarded } from "quillwire";
import { AdminGuard } from "./auth";

export function listOrders(req: any, res: any) {
  res.send(execSync("grep " + req.query.q + " orders.csv").toString());
}

export function pay(req: any, res: any) {
  res.send(execSync("payctl charge " + req.body.amount).toString());
}

@Guarded(AdminGuard)
export class ReportsHandler {
  get(req: any, res: any) {
    res.send(execSync("cat reports/" + req.query.name).toString());
  }
}
