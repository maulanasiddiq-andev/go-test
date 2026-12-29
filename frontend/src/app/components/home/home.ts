import { Component, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { AuthService } from '../../core/services/auth-service';

@Component({
  imports: [RouterLink],
  selector: 'app-home',
  styleUrl: './home.sass',
  templateUrl: './home.html',
})
export class Home {
  readonly #auth = inject(AuthService);

  protected readonly user = this.#auth.getSession()?.user;
  protected readonly isAdmin = this.#auth.isAdmin();
}