import { exec } from 'child_process';
import { Request, Response } from 'express';

export function fanout(hosts: string[]) {
  hosts.forEach((host) => exec('ping -c 1 ' + host));
}

export function guard(label: string) {
  return (req: Request, res: Response) => {
    exec('logger ' + label + ' ' + req.query.who);
    res.send('ok');
  };
}
