import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import { User } from '../types/api';

interface AuthState {
  status: 'booting' | 'authenticated' | 'unauthenticated';
  user: User | null;
  accessToken: string | null;
}

const initialState: AuthState = {
  status: 'booting',
  user: null,
  accessToken: null,
};

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    credentialsReceived(
      state,
      action: PayloadAction<{ user: User; accessToken: string }>,
    ) {
      state.status = 'authenticated';
      state.user = action.payload.user;
      state.accessToken = action.payload.accessToken;
    },
    loggedOut(state) {
      state.status = 'unauthenticated';
      state.user = null;
      state.accessToken = null;
    },
  },
});

export const { credentialsReceived, loggedOut } = authSlice.actions;
export default authSlice.reducer;
