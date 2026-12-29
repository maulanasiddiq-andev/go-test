import { Component, inject, signal } from '@angular/core';
import { form, FormField, required, submit } from '@angular/forms/signals';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { InputField } from '../../shared/input-field/input-field';
import { AuthService } from '../../core/services/auth-service';
import { firstValueFrom } from 'rxjs';

@Component({
  imports: [FormField, InputField, RouterLink],
  selector: 'app-login',
  styleUrl: './login.sass',
  templateUrl: './login.html',
})
export class Login {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly model = signal({ identifier: '', password: '' });
  protected readonly error = signal('');
  protected readonly sessionEnded = inject(ActivatedRoute).snapshot.queryParamMap.get('reason') === 'session';
  protected readonly registered = inject(ActivatedRoute).snapshot.queryParamMap.get('registered') === 'true';

  protected readonly loginForm = form(this.model, f => {
    required(f.identifier, { message: 'Enter your email or username.' });
    required(f.password, { message: 'Enter your password.' });
  });

  protected onSubmit(event: Event) {
    event.preventDefault();
    submit(this.loginForm, async () => {
      this.error.set('');
      try {
        const { identifier, password } = this.model();
        await firstValueFrom(this.auth.login(identifier, password));
        await this.router.navigateByUrl('/home');
      } catch {
        this.error.set('Login failed. Check your details, then try again.');
      }
    });
  }
}
