import { Component, inject, OnInit, signal } from '@angular/core';
import { UserService } from '../../core/services/user-service';
import { AuthService } from '../../core/services/auth-service';
import { User } from '../../core/models/user';
import { RouterLink } from '@angular/router';

@Component({
  imports: [RouterLink],
  selector: 'app-users',
  styleUrl: './users.sass',
  templateUrl: './users.html',
})
export class Users implements OnInit {
  readonly #userService = inject(UserService);
  protected readonly myId = inject(AuthService).getSession()?.user.id;

  protected readonly users = signal<User[]>([]);
  protected readonly message = signal('');
  protected readonly error = signal('');

  ngOnInit(): void {
    this.#userService.getUsers().subscribe({
      next: (res) => this.users.set(res.data),
      error: () => this.error.set('Could not load users.'),
    });
  }

  protected forceLogout(user: User): void {
    if (!confirm(`Log ${user.name} out of all devices?`)) return;
    this.message.set('');
    this.error.set('');
    this.#userService.forceLogout(user.id).subscribe({
      next: () => this.message.set(`${user.name} was logged out.`),
      error: () => this.error.set('Could not log that user out.'),
    });
  }
}