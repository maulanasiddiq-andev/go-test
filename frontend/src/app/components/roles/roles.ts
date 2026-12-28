import { Component } from '@angular/core';

@Component({
  imports: [],
  selector: 'app-roles',
  styleUrl: './roles.sass',
  templateUrl: './roles.html',
})
export class Roles {
  protected readonly roles = [
    { name: 'Admin', access: 'Manage users and roles' },
    { name: 'Editor', access: 'Edit content' },
  ];
}
