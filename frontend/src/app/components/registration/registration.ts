import { Component, inject, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { email, form, FormField, maxLength, minLength, pattern, required, submit, validate } from '@angular/forms/signals';
import { HttpErrorResponse } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
import { AuthService } from '../../core/services/auth-service';
import { InputField } from '../../shared/input-field/input-field';

@Component({
  imports: [FormField, InputField, RouterLink],
  selector: 'app-registration',
  styleUrl: './registration.sass',
  templateUrl: './registration.html',
})
export class Registration {
  private readonly model = signal({ username: '', email: '', password: '', confirmPassword: '' });
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  protected readonly error = signal('');

  protected readonly registerForm = form(this.model, f => {
    required(f.username, { message: 'Enter a username.' });
    minLength(f.username, 3, { message: 'Use at least 3 characters.' });
    maxLength(f.username, 20, { message: 'Use 20 characters or fewer.' });
    pattern(f.username, /^[a-zA-Z0-9_]*$/, { message: 'Use only letters, numbers and underscores.' });

    required(f.email, { message: 'Enter your email.' });
    email(f.email, { message: 'Enter a valid email, like you@example.com.' });

    required(f.password, { message: 'Enter a password.' });
    minLength(f.password, 8, { message: 'Use at least 8 characters.' });
    maxLength(f.password, 72, { message: 'Use 72 characters or fewer.' });
    pattern(f.password, /^(?=.*[A-Za-z])(?=.*\d).*$/, { message: 'Include at least one letter and one number.' });

    required(f.confirmPassword, { message: 'Confirm your password.' });
    validate(f.confirmPassword, ({ value, valueOf }) =>
      value() === valueOf(f.password) ? undefined : { kind: 'mismatch', message: 'Passwords do not match.' });
  });

  protected onSubmit(event: Event) {
    event.preventDefault();
    submit(this.registerForm, async () => {
      this.error.set('');
      try {
        const { username, email, password } = this.model();
        await firstValueFrom(this.auth.register(username, email, password));
        await this.router.navigate(['/login'], { queryParams: { registered: 'true' } });
      } catch (err) {
        this.error.set(
          err instanceof HttpErrorResponse && err.status === 409
            ? 'That email or username is already taken.'
            : 'Registration failed. Please try again.',
        );
      }
    });
  }
}
