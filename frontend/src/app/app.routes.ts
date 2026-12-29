import { Routes } from '@angular/router';
import { Login } from './components/login/login';
import { Registration } from './components/registration/registration';
import { authGuard } from './core/guards/auth-guard';
import { adminGuard } from './core/guards/admin-guard-guard';

export const routes: Routes = [
  { path: 'login', component: Login },
  { path: 'register', component: Registration },
  {
    path: '',
    canActivate: [authGuard],
    canActivateChild: [authGuard], // checks expiry again when moving between pages
    loadComponent: () => import('./layouts/main-layout/main-layout').then((m) => m.MainLayout),
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'home' },
      { path: 'home', loadComponent: () => import('./components/home/home').then((m) => m.Home) },
      { path: 'profile', loadComponent: () => import('./components/profile/profile').then((m) => m.ProfilePage) },
      { path: 'users', canActivate: [adminGuard], loadComponent: () => import('./components/users/users').then((m) => m.Users) },
      { path: 'users/:id', canActivate: [adminGuard], loadComponent: () => import('./components/user-profile/user-profile').then((m) => m.UserProfile) },
      { path: 'roles', canActivate: [adminGuard], loadComponent: () => import('./components/roles/roles').then((m) => m.Roles) },
      { path: 'sessions', canActivate: [adminGuard], loadComponent: () => import('./components/sessions/sessions').then((m) => m.Sessions) },
    ],
  },
  { path: '**', redirectTo: '' },
];