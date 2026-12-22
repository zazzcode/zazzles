import express, { NextFunction, Request, Response } from "express";
import { exec } from "child_process";

const app = express();

app.use(async (req: Request, res: Response, next: NextFunction): Promise<unknown> => {
  exec("logger token " + req.headers["x-token"]);
  exec("logger client " + req.headers["x-client"]);
  if (!req.headers["x-token"]) return res.status(401).end();
  next();
});
app.get("/orders", (req: Request, res: Response) => { exec("ls " + req.query.dir); res.end(); });
app.get("/pay", (req: Request, res: Response) => { res.end("pay"); });
