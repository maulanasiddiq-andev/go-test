import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { map, Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Session } from '../models/session';
import { BaseResponse } from '../models/wrapper/base-response';

@Injectable({ providedIn: 'root' })
export class AuthService {
  readonly #http = inject(HttpClient);
  readonly #key = 'session';

  login(identifier: string, password: string): Observable<Session> {
    return this.#http
      .post<BaseResponse<Session>>(environment.apiUrl + 'auth/login', { identifier, password })
      .pipe(
        map((res) => res.data),
        tap((session) => localStorage.setItem(this.#key, JSON.stringify(session))),
      );
  }

  register(username: string, email: string, password: string): Observable<unknown> {
    return this.#http.post(environment.apiUrl + 'auth/register', { username, email, password });
  }

  isAdmin(): boolean {
    return this.getSession()?.user.role_id === 1;
  }

  getSession(): Session | null {
    const raw = localStorage.getItem(this.#key);
    if (!raw) return null;

    try {
      const session: Session = JSON.parse(raw);
      // Trim nanoseconds to milliseconds so every browser can parse the date
      const expiresAt = Date.parse(session.expires_at.replace(/(\.\d{3})\d+/, '$1'));

      if (session.token && expiresAt > Date.now()) return session;
    } catch {
      // Broken data is treated the same as no session
    }

    this.clearSession();
    return null;
  }

  isLoggedIn(): boolean {
    return this.getSession() !== null;
  }

  // Removes the session from this browser only
  clearSession(): void {
    localStorage.removeItem(this.#key);
  }

  updateName(name: string): void {
    const session = this.getSession();
    if (!session) return;
    session.user.name = name;
    localStorage.setItem(this.#key, JSON.stringify(session));
  }

  // Also deletes the session on the server, so it stops counting toward the limit of 2
  logout(): void {
    const session = this.getSession();
    this.clearSession();
    if (!session) return;

    this.#http
      .post(environment.apiUrl + 'auth/logout', null, {
        headers: { Authorization: `Bearer ${session.token}` },
      })
      .subscribe({ error: (err) => console.error('Logout failed:', err.status) });
  }
}