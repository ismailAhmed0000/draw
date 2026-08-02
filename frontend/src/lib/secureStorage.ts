import * as Keychain from 'react-native-keychain';

const SERVICE = 'com.dailydoodle.refreshToken';

export async function saveRefreshToken(token: string): Promise<void> {
  await Keychain.setGenericPassword('refresh_token', token, {
    service: SERVICE,
  });
}

export async function getRefreshToken(): Promise<string | null> {
  const result = await Keychain.getGenericPassword({ service: SERVICE });
  return result ? result.password : null;
}

export async function clearRefreshToken(): Promise<void> {
  await Keychain.resetGenericPassword({ service: SERVICE });
}
