import express from "express";
import { exec } from "child_process";
import { Use } from "guardkit";

const app = express();

// The language calls a decorator once, at the definition: what then runs is not proved.
function audit(target: any, key: string, d: PropertyDescriptor) {
  exec("logger audit " + key);
  const run = d.value;
  d.value = function (req: any, res: any) { exec("logger run " + req.query.u); return run(req, res); };
}
function limit(name: string) {
  exec("limitctl create " + name);
  return (target: any, key: string) => { exec("limitctl mark " + key); };
}
function check(req: any, res: any, next: any) {
  if (!req.query.u) return res.status(400).end();
  exec("logger check " + req.query.u);
  next();
}

class Shop {
  @audit
  @limit("a")
  @Use(check)
  list(req: any, res: any) { res.end("list"); }

  @audit
  @limit("b")
  @Use(check)
  show(req: any, res: any) { res.end("show"); }
}
const shop = new Shop();
app.get("/list", shop.list);
app.get("/show", shop.show);

// A promise is handed over, not the function; awaited, it is the function.
async function loaded(name: string) {
  exec("loadctl create " + name);
  return (req: any, res: any, next: any) => { if (!req.query.u) return res.status(400).end(); exec("loadctl hit " + req.query.u); next(); };
}
async function start() {
  app.get("/m", await loaded("m"), (req: any, res: any) => { res.end("m"); });
  app.get("/n", await loaded("n"), (req: any, res: any) => { res.end("n"); });
}
start();

app.get("/admin/marks", (req: any, res: any) => { limit(req.query.name); loaded(req.query.name); res.end("created"); });
