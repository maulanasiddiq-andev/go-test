import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { environment } from '../../../environments/environment';
import { Observable } from 'rxjs';
import { BaseResponse } from '../models/wrapper/base-response';
import { User } from '../models/user';
import { Profile } from './profile-service';

@Injectable({ providedIn: 'root' })
export class UserService {
  #http = inject(HttpClient);
  apiUrl: string = environment.apiUrl + "users";

  getUsers(): Observable<BaseResponse<User[]>> {
    return this.#http.get<BaseResponse<User[]>>(this.apiUrl);
  }

  forceLogout(id: number) {
    return this.#http.delete(`${this.apiUrl}/${id}/sessions`);
  }

  getProfile(id: number) {
    return this.#http.get<BaseResponse<Profile>>(`${this.apiUrl}/${id}/profile`);
  }
}
