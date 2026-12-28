import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { environment } from '../../../environments/environment';
import { BaseResponse } from '../models/wrapper/base-response';

export interface SessionInfo {
  id: number;
  name: string;
  email: string;
  device_info: string;
  created_at: string;
}

@Injectable({ providedIn: 'root' })
export class SessionService {
  readonly #http = inject(HttpClient);
  readonly #url = environment.apiUrl + 'sessions';

  getSessions() {
    return this.#http.get<BaseResponse<SessionInfo[]>>(this.#url);
  }

  terminate(id: number) {
    return this.#http.delete(`${this.#url}/${id}`);
  }
}