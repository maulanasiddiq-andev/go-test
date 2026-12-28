import { HttpClient } from '@angular/common/http';
import { afterNextRender, Component, DestroyRef, inject } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterOutlet } from '@angular/router';
import { catchError, EMPTY, exhaustMap, filter, fromEvent, interval, merge, startWith } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AuthService } from '../../core/services/auth-service';
import { Navbar } from '../../shared/navbar/navbar';

@Component({
  imports: [Navbar, RouterOutlet],
  selector: 'app-main-layout',
  styleUrl: './main-layout.sass',
  templateUrl: './main-layout.html',
})
export class MainLayout {
  readonly #auth = inject(AuthService);
  readonly #router = inject(Router);
  readonly #http = inject(HttpClient);
  readonly #destroyRef = inject(DestroyRef);

  constructor() {
    // Runs in the browser only, never during prerendering
    afterNextRender(() => this.#watchSession());
  }

  // Checks the session on page change, on window focus and every 15 seconds
  #watchSession(): void {
    merge(
      interval(15_000),
      fromEvent(window, 'focus'),
      this.#router.events.pipe(filter((e) => e instanceof NavigationEnd)),
    )
      .pipe(
        startWith(null),
        exhaustMap(() => this.#checkSession()),
        takeUntilDestroyed(this.#destroyRef),
      )
      .subscribe();
  }

  #checkSession() {
    const session = this.#auth.getSession();
    if (!session) {
      this.#router.navigate(['/login'], { queryParams: { reason: 'session' } });
      return EMPTY;
    }

    // Any route protected by the backend works here. A 401 is handled by the interceptor.
    return this.#http
      .get(environment.apiUrl + 'users/' + session.user.id)
      .pipe(catchError(() => EMPTY));
  }
}