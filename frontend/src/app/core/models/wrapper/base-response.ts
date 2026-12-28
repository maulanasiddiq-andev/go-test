import { IBaseResponse } from "./ibase-response";

export class BaseResponse<T> implements IBaseResponse<T> {
    data: T
}