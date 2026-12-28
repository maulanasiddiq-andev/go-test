import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { environment } from '../../../environments/environment';
import { Observable } from 'rxjs';
import { BaseResponse } from '../models/wrapper/base-response';
import { Role } from '../models/role';

@Injectable({ providedIn: 'root' })
export class RoleService {
  #http = inject(HttpClient);
  apiUrl: string = environment.apiUrl + "roles";

  getRoles(): Observable<BaseResponse<Role[]>> {
    return this.#http.get<BaseResponse<Role[]>>(this.apiUrl);
  }

  getRoleById(id: number): Observable<BaseResponse<Role>> {
    return this.#http.get<BaseResponse<Role>>(this.apiUrl + "/" + id);
  }
}
