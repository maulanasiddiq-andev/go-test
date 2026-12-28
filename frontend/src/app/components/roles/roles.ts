import { Component, inject, OnInit, signal } from '@angular/core';
import { RoleService } from '../../core/services/role-service';
import { Role } from '../../core/models/role';

@Component({
  imports: [],
  selector: 'app-roles',
  styleUrl: './roles.sass',
  templateUrl: './roles.html',
})
export class Roles implements OnInit {
  readonly #roleService = inject(RoleService);

  roles = signal<Role[]>([]);

  ngOnInit(): void {
    this.getRoles();
  }

  getRoles() {
    this.#roleService.getRoles().subscribe((result) => {
      this.roles.set(result.data);
    })
  }
}
