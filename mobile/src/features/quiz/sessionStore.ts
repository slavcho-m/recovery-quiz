import { read, write } from '../../shared/storage';

// The session ID is the only thing the app keeps about a quiz.
const SESSION_KEY = 'rq.sessionId';

export const sessionStore = {
  get: () => read(SESSION_KEY),
  set: (id: string) => write(SESSION_KEY, id),
  clear: () => write(SESSION_KEY, null),
};
