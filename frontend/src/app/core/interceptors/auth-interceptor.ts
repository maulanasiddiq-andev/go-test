import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AuthService } from '../services/auth-service';

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  // Never send the token to other servers
  if (!req.url.startsWith(environment.apiUrl)) return next(req);

  const auth = inject(AuthService);
  const router = inject(Router);
  const token = auth.getSession()?.token;

  const request = token
    ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } })
    : req;

  return next(request).pipe(
    catchError((err: HttpErrorResponse) => {
      // A 401 from auth/login only means a wrong password
      const isAuthCall = req.url.startsWith(environment.apiUrl + 'auth/');

      if (err.status === 401 && !isAuthCall) {
        const current = auth.getSession();
        // Ignore a late 401 that belongs to an older session
        if (!current || current.token === token) {
          auth.clearSession();
          router.navigate(['/login'], { queryParams: { reason: 'session' } });
        }
      }
      return throwError(() => err);
    }),
  );
};