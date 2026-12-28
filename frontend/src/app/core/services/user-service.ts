import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { environment } from '../../../environments/environment';
import { Observable } from 'rxjs';
import { BaseResponse } from '../models/wrapper/base-response';
import { User } from '../models/user';

@Injectable({ providedIn: 'root' })
export class UserService {
  #http = inject(HttpClient);
  apiUrl: string = environment.apiUrl + "users";

  getUsers(): Observable<BaseResponse<User[]>> {
    return this.#http.get<BaseResponse<User[]>>(this.apiUrl);
  }

  getUserById(id: number): Observable<BaseResponse<User>> {
    return this.#http.get<BaseResponse<User>>(this.apiUrl + "/" + id);
  }
}
