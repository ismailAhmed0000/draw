import { apiSlice } from './apiSlice';
import { AuthResponse, User } from '../../types/api';

export const authApi = apiSlice.injectEndpoints({
  endpoints: builder => ({
    signup: builder.mutation<
      AuthResponse,
      { name: string; email: string; password: string; timezone: string }
    >({
      query: body => ({ url: '/auth/signup', method: 'POST', body }),
    }),
    login: builder.mutation<AuthResponse, { email: string; password: string }>({
      query: body => ({ url: '/auth/login', method: 'POST', body }),
    }),
    refresh: builder.mutation<AuthResponse, { refresh_token: string }>({
      query: body => ({ url: '/auth/refresh', method: 'POST', body }),
    }),
    logout: builder.mutation<void, { refresh_token: string }>({
      query: body => ({ url: '/auth/logout', method: 'POST', body }),
    }),
    getMe: builder.query<User, void>({
      query: () => '/auth/me',
    }),
  }),
});

export const {
  useSignupMutation,
  useLoginMutation,
  useLogoutMutation,
  useGetMeQuery,
} = authApi;
