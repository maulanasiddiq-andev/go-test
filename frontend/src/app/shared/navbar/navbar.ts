import { Component, inject } from '@angular/core';
import { RouterLink, RouterLinkActive } from '@angular/router';
import { AuthService } from '../../core/services/auth-service';

@Component({
  imports: [RouterLink, RouterLinkActive],
  selector: 'app-navbar',
  styleUrl: './navbar.sass',
  templateUrl: './navbar.html',
})
export class Navbar {
  protected readonly auth = inject(AuthService);
  
  protected readonly menu = [
    { label: 'Home', path: '/home' },
    { label: 'Profile', path: '/profile' },
    { label: 'Users', path: '/users', adminOnly: true },
    { label: 'Roles', path: '/roles', adminOnly: true },
    { label: 'Sessions', path: '/sessions', adminOnly: true },
  ].filter((item) => !item.adminOnly || this.auth.isAdmin());
}
