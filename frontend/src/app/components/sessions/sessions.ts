import { DatePipe } from '@angular/common';
import { Component, inject, OnInit, signal } from '@angular/core';
import { SessionInfo, SessionService } from '../../core/services/session-service';

@Component({
  imports: [DatePipe],
  selector: 'app-sessions',
  templateUrl: './sessions.html',
})
export class Sessions implements OnInit {
  readonly #service = inject(SessionService);

  protected readonly sessions = signal<SessionInfo[]>([]);
  protected readonly error = signal('');

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.error.set('');
    this.#service.getSessions().subscribe({
      next: (res) => this.sessions.set(res.data),
      error: () => this.error.set('Could not load sessions.'),
    });
  }

  protected terminate(session: SessionInfo): void {
    if (!confirm(`Terminate the session for ${session.email}?`)) return;

    this.#service.terminate(session.id).subscribe({
      next: () => this.load(),
      error: () => this.error.set('Could not terminate the session. Refresh and try again.'),
    });
  }
}