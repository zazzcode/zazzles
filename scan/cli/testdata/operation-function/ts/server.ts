import express, { Request, Response } from 'express';
import { exec } from 'child_process';
import { relay } from './lib/relay';
import { fanout, guard } from './lib/tasks';

const app = express();

app.post('/alerts', async (req: Request, res: Response) => {
  await relay(req.body.target, req.body.note);
  res.send('ok');
});

app.post('/beacons', async (req: Request, res: Response) => {
  await relay(req.query.target as string, req.query.note as string);
  res.send('ok');
});

app.get('/ping', (req: Request, res: Response) => {
  exec('ping -c 1 ' + req.query.host);
  res.send('sent');
});

app.get('/digest', sendDigest);

app.post('/batch', async (req: Request, res: Response) => {
  fanout(req.body.hosts);
  res.send('queued');
});

app.get('/guarded', guard('audit'));

async function sendDigest(req: Request, res: Response) {
  exec(
    'mail ' + req.query.to,
  );
  res.send('done');
}

app.listen(3000);
