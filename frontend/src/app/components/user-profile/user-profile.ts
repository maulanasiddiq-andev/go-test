import { Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { UserService } from '../../core/services/user-service';
import { Profile } from '../../core/services/profile-service';

@Component({
  imports: [RouterLink],
  selector: 'app-user-profile',
  templateUrl: './user-profile.html',
})
export class UserProfile implements OnInit {
  readonly #service = inject(UserService);
  readonly #route = inject(ActivatedRoute);

  protected readonly profile = signal<Profile | null>(null);
  protected readonly error = signal('');

  ngOnInit(): void {
    const id = Number(this.#route.snapshot.paramMap.get('id'));
    this.#service.getProfile(id).subscribe({
      next: (res) => this.profile.set(res.data),
      error: () => this.error.set('Could not load this profile.'),
    });
  }
}