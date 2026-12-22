import { execSync } from "child_process";
import { Relay, Channel } from "quillwire";
import { checkToken, checkQuota, logFinish } from "./auth";
import { listOrders, pay, ReportsHandler } from "./handlers";
import { warmCache, notifyOps } from "./ops";
import { install } from "./wiring";

const hub = new Relay();
const feed = new Channel();

hub.attach(checkToken);
hub.attach("auth.auditRequest");
hub.onBoot(warmCache);
feed.listen(notifyOps);

hub.route("/orders", listOrders);
hub.route("/pay", checkQuota, pay);
hub.mount("/reports", ReportsHandler);
hub.route("/echo", (req: any, res: any) => {
  const out = execSync("echo " + req.query.msg).toString();
  res.once("finish", logFinish);
  res.send(out);
});

install(hub);
