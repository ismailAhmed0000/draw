import { configureStore } from '@reduxjs/toolkit';
import { apiSlice } from '../../../src/store/api/apiSlice';
import { doodleApi } from '../../../src/store/api/doodleEndpoints';
import authReducer from '../../../src/store/authSlice';
import * as secureStorage from '../../../src/lib/secureStorage';

jest.mock('../../../src/lib/secureStorage');

function buildStore() {
  return configureStore({
    reducer: { auth: authReducer, [apiSlice.reducerPath]: apiSlice.reducer },
    middleware: (gdm) => gdm().concat(apiSlice.middleware),
  });
}

function jsonResponse(status: number, body: unknown) {
  const response = {
    ok: status >= 200 && status < 300,
    status,
    headers: { get: () => 'application/json' },
    json: async () => body,
    text: async () => JSON.stringify(body),
    clone(): any {
      return response;
    },
  };
  return Promise.resolve(response as unknown as Response);
}

describe('baseQueryWithReauth', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    (secureStorage.getRefreshToken as jest.Mock).mockResolvedValue('old-refresh');
  });

  it('refreshes once on 401, persists the new refresh token, and retries the original request', async () => {
    let doodlesCallCount = 0;
    globalThis.fetch = jest.fn((request: Request) => {
      const u = request.url;
      if (u.includes('/auth/refresh')) {
        return jsonResponse(200, {
          user: { id: '1', email: 'a@b.com', name: 'A', timezone: 'UTC', created_at: '' },
          access_token: 'new-access',
          refresh_token: 'new-refresh',
          expires_in: 900,
        });
      }
      doodlesCallCount += 1;
      if (doodlesCallCount === 1) {
        return jsonResponse(401, { error: { code: 'unauthorized', message: 'expired' } });
      }
      return jsonResponse(200, { doodles: [] });
    }) as unknown as typeof fetch;

    const store = buildStore();
    const result = await store.dispatch(
      doodleApi.endpoints.getDoodleRange.initiate({ start: '2026-01-01', end: '2026-01-31' }),
    );

    expect(result.status).toBe('fulfilled');
    expect(secureStorage.saveRefreshToken).toHaveBeenCalledWith('new-refresh');
    expect(store.getState().auth.accessToken).toBe('new-access');
    expect(doodlesCallCount).toBe(2); // original 401 + the retry after refresh
  });

  it('logs out and clears the refresh token when refresh itself fails', async () => {
    globalThis.fetch = jest.fn((request: Request) => {
      if (request.url.includes('/auth/refresh')) {
        return jsonResponse(401, { error: { code: 'invalid_refresh_token', message: 'bad' } });
      }
      return jsonResponse(401, { error: { code: 'unauthorized', message: 'expired' } });
    }) as unknown as typeof fetch;

    const store = buildStore();
    await store.dispatch(doodleApi.endpoints.getDoodleRange.initiate({ start: '2026-01-01', end: '2026-01-31' }));

    expect(secureStorage.clearRefreshToken).toHaveBeenCalled();
    expect(store.getState().auth.status).toBe('unauthenticated');
  });
});
