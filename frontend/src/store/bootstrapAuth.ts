import { createAsyncThunk } from '@reduxjs/toolkit';
import {
  getRefreshToken,
  saveRefreshToken,
  clearRefreshToken,
} from '../lib/secureStorage';
import { credentialsReceived, loggedOut } from './authSlice';
import { authApi } from './api/authEndpoints';
import type { AppDispatch } from './index';

export const bootstrapAuth = createAsyncThunk<
  void,
  void,
  { dispatch: AppDispatch }
>('auth/bootstrap', async (_, { dispatch }) => {
  const refreshToken = await getRefreshToken();
  if (!refreshToken) {
    dispatch(loggedOut());
    return;
  }
  try {
    const result = await dispatch(
      authApi.endpoints.refresh.initiate({ refresh_token: refreshToken }),
    ).unwrap();
    await saveRefreshToken(result.refresh_token);
    dispatch(
      credentialsReceived({
        user: result.user,
        accessToken: result.access_token,
      }),
    );
  } catch {
    await clearRefreshToken();
    dispatch(loggedOut());
  }
});
