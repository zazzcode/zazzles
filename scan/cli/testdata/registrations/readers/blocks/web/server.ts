import express, { NextFunction, Request, Response } from "express";
import { exec } from "child_process";
import { list } from "./list";

const app = express();

export function audit(req: Request, res: Response, next: NextFunction): void {
  if (!req.query.user) { res.status(400).end(); return; }
  exec("logger user " + req.query.user);
  list().then((rows: string[]): void => {
    exec("logger rows " + req.query.user);
    next();
  });
}
app.get("/orders", audit, (req: Request, res: Response) => { res.end("orders"); });
app.get("/pay", audit, (req: Request, res: Response) => { res.end("pay"); });
