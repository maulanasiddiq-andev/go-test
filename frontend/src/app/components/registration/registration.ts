import { Component, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { InputField } from '../../shared/input-field/input-field';
import { email, form, FormField, maxLength, minLength, pattern, required, validate } from '@angular/forms/signals';

@Component({
  imports: [FormField, InputField, RouterLink],
  selector: 'app-registration',
  styleUrl: './registration.sass',
  templateUrl: './registration.html',
})
export class Registration {
  private readonly model = signal({ username: '', email: '', password: '', confirmPassword: '' });
  protected readonly done = signal(false);

  protected readonly registerForm = form(this.model, f => {
    required(f.username, { message: 'Enter a username.' });
    minLength(f.username, 3, { message: 'Use at least 3 characters.' });
    maxLength(f.username, 20, { message: 'Use 20 characters or fewer.' });
    pattern(f.username, /^[a-zA-Z0-9_]*$/, { message: 'Use only letters, numbers and underscores.' });

    required(f.email, { message: 'Enter your email.' });
    email(f.email, { message: 'Enter a valid email, like you@example.com.' });

    required(f.password, { message: 'Enter a password.' });
    minLength(f.password, 8, { message: 'Use at least 8 characters.' });
    pattern(f.password, /^(?=.*[A-Za-z])(?=.*\d).*$/, { message: 'Include at least one letter and one number.' });

    required(f.confirmPassword, { message: 'Confirm your password.' });
    validate(f.confirmPassword, ({ value, valueOf }) =>
      value() === valueOf(f.password) ? undefined : { kind: 'mismatch', message: 'Passwords do not match.' });
  });

  protected onSubmit(event: Event) {
    
  }
}
