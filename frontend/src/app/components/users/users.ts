import { Component, inject, OnInit, signal } from '@angular/core';
import { UserService } from '../../core/services/user-service';
import { User } from '../../core/models/user';

@Component({
  imports: [],
  selector: 'app-users',
  styleUrl: './users.sass',
  templateUrl: './users.html',
})
export class Users implements OnInit {
  readonly #userService = inject(UserService);

  users = signal<User[]>([]);

  ngOnInit(): void {
    this.getUsers();
  }

  getUsers() {
    this.#userService.getUsers().subscribe((result) => {
      this.users.set(result.data);
    })
  }
}
