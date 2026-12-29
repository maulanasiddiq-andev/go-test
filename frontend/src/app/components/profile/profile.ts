import { Component, inject, OnInit, signal } from '@angular/core';
import { form, FormField, maxLength, pattern, required, submit } from '@angular/forms/signals';
import { firstValueFrom } from 'rxjs';
import { AuthService } from '../../core/services/auth-service';
import { Profile, ProfileService } from '../../core/services/profile-service';
import { InputField } from '../../shared/input-field/input-field';
import { TextareaField } from '../../shared/textarea-field/textarea-field';
import { HttpErrorResponse } from '@angular/common/http';

@Component({
  imports: [FormField, InputField, TextareaField],
  selector: 'app-profile',
  templateUrl: './profile.html',
})
export class ProfilePage implements OnInit {
  readonly #service = inject(ProfileService);
  readonly #auth = inject(AuthService);

  protected readonly model = signal<Profile>({ name: '', email: '', address: '', wa_number: '', birth_date: '' });
  protected readonly loaded = signal(false);
  protected readonly message = signal('');
  protected readonly error = signal('');

  protected readonly profileForm = form(this.model, f => {
    required(f.name, { message: 'Enter a username.' });
    pattern(f.name, /^[a-zA-Z0-9_]{3,20}$/, { message: 'Use 3 to 20 letters, numbers or underscores.' });
    maxLength(f.address, 500, { message: 'Use 500 characters or fewer.' });
    pattern(f.wa_number, /^(\+?\d{8,15})?$/, { message: 'Use 8 to 15 digits, like +628123456789.' });
  });

  ngOnInit(): void {
    this.#service.get().subscribe({
      next: (res) => {
        this.model.set(res.data);
        this.loaded.set(true);
      },
      error: () => this.error.set('Could not load your profile.'),
    });
  }

  protected onSubmit(event: Event) {
    event.preventDefault();
    submit(this.profileForm, async () => {
      this.message.set('');
      this.error.set('');
      try {
        const res = await firstValueFrom(this.#service.update(this.model()));
        this.model.set(res.data);
        this.#auth.updateName(res.data.name);
        this.message.set('Profile saved.');
      } catch (err) {
        this.error.set(
          err instanceof HttpErrorResponse && err.status === 409
            ? 'That username is already taken.'
            : 'Could not save your profile.',
        );
      }
    });
  }
}