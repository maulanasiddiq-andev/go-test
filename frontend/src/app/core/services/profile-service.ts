import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { environment } from '../../../environments/environment';
import { BaseResponse } from '../models/wrapper/base-response';

export interface Profile {
  name: string;
  email: string;
  address: string;
  wa_number: string;
  birth_date: string;
}

@Injectable({ providedIn: 'root' })
export class ProfileService {
  readonly #http = inject(HttpClient);
  readonly #url = environment.apiUrl + 'profile';

  get() {
    return this.#http.get<BaseResponse<Profile>>(this.#url);
  }

  update(profile: Profile) {
    return this.#http.put<BaseResponse<Profile>>(this.#url, profile);
  }
}