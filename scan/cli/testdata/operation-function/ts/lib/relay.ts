import { exec } from 'child_process';

export const relay = async (target: string, note: string): Promise<void> => {
  await fetch(target);
  exec('logger ' + note);
};
