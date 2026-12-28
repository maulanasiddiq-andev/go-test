import { User } from './user';

export interface Session {
  token: string;
  expires_at: string;
  message: string;
  user: User;
}