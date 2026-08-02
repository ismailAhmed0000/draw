import {
  BaseQueryFn,
  FetchArgs,
  fetchBaseQuery,
  FetchBaseQueryError,
} from '@reduxjs/toolkit/query/react';
import { Mutex } from 'async-mutex';
import type { RootState } from '../index';
import { credentialsReceived, loggedOut } from '../authSlice';
import {
  getRefreshToken,
  saveRefreshToken,
  clearRefreshToken,
} from '../../lib/secureStorage';
import { API_BASE_URL } from '../../lib/config';
import { AuthResponse } from '../../types/api';

const mutex = new Mutex();

const rawBaseQuery = fetchBaseQuery({
  baseUrl: API_BASE_URL,
  prepareHeaders: (headers, { getState }) => {
    const token = (getState() as RootState).auth.accessToken;
    if (token) headers.set('Authorization', `Bearer ${token}`);
    return headers;
  },
});

export const baseQueryWithReauth: BaseQueryFn<
  string | FetchArgs,
  unknown,
  FetchBaseQueryError
> = async (args, api, extraOptions) => {
  await mutex.waitForUnlock();
  let result = await rawBaseQuery(args, api, extraOptions);

  const isRefreshCall =
    typeof args !== 'string' && args.url === '/auth/refresh';

  if (result.error?.status === 401 && !isRefreshCall) {
    if (!mutex.isLocked()) {
      const release = await mutex.acquire();
      try {
        const refreshToken = await getRefreshToken();
        if (!refreshToken) {
          api.dispatch(loggedOut());
          await clearRefreshToken();
          return result;
        }

        const refreshResult = await rawBaseQuery(
          {
            url: '/auth/refresh',
            method: 'POST',
            body: { refresh_token: refreshToken },
          },
          api,
          extraOptions,
        );

        if (refreshResult.data) {
          const data = refreshResult.data as AuthResponse;
          await saveRefreshToken(data.refresh_token);
          api.dispatch(
            credentialsReceived({
              user: data.user,
              accessToken: data.access_token,
            }),
          );
          result = await rawBaseQuery(args, api, extraOptions);
        } else {
          api.dispatch(loggedOut());
          await clearRefreshToken();
        }
      } finally {
        release();
      }
    } else {
      await mutex.waitForUnlock();
      result = await rawBaseQuery(args, api, extraOptions);
    }
  }

  return result;
};
