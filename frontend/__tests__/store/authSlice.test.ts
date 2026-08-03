import reducer, { credentialsReceived, loggedOut } from '../../src/store/authSlice';

const user = { id: '1', email: 'a@b.com', name: 'A', timezone: 'UTC', created_at: '' };

describe('authSlice', () => {
  it('starts in the booting state', () => {
    expect(reducer(undefined, { type: '@@INIT' }).status).toBe('booting');
  });

  it('credentialsReceived sets authenticated state', () => {
    const state = reducer(undefined, credentialsReceived({ user, accessToken: 'token' }));
    expect(state.status).toBe('authenticated');
    expect(state.accessToken).toBe('token');
    expect(state.user).toEqual(user);
  });

  it('loggedOut clears the state', () => {
    const authed = reducer(undefined, credentialsReceived({ user, accessToken: 'token' }));
    const state = reducer(authed, loggedOut());
    expect(state.status).toBe('unauthenticated');
    expect(state.accessToken).toBeNull();
    expect(state.user).toBeNull();
  });
});
