import React from 'react';
import { View, KeyboardAvoidingView, Platform, Text } from 'react-native';
import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import AppHeader from '../../components/AppHeader';
import DoodleWordmark from '../../components/DoodleWordmark';
import TextField from '../../components/TextField';
import PrimaryButton from '../../components/PrimaryButton';
import LinkText from '../../components/LinkText';
import { useLoginMutation } from '../../store/api/authEndpoints';
import { useAppDispatch } from '../../store/hooks';
import { credentialsReceived } from '../../store/authSlice';
import { saveRefreshToken } from '../../lib/secureStorage';

const schema = z.object({
  email: z.string().email('Enter a valid email'),
  password: z.string().min(1, 'Password is required'),
});
type FormValues = z.infer<typeof schema>;

export default function LoginScreen({ navigation }: any) {
  const dispatch = useAppDispatch();
  const [login, { isLoading, error }] = useLoginMutation();
  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema) });

  async function onSubmit(values: FormValues) {
    const result = await login(values).unwrap();
    await saveRefreshToken(result.refresh_token);
    dispatch(credentialsReceived({ user: result.user, accessToken: result.access_token }));
  }

  return (
    <KeyboardAvoidingView className="flex-1 bg-doodle-cream" behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <AppHeader />
      <View className="flex-1 px-6 pt-10">
        <DoodleWordmark subtitle="a little doodle a day" />

        <View className="mt-10">
          <Controller
            control={control}
            name="email"
            render={({ field: { onChange, value } }) => (
              <TextField
                testID="email-input"
                placeholder="Email"
                autoCapitalize="none"
                keyboardType="email-address"
                value={value}
                onChangeText={onChange}
                error={errors.email?.message}
              />
            )}
          />
          <Controller
            control={control}
            name="password"
            render={({ field: { onChange, value } }) => (
              <TextField
                testID="password-input"
                placeholder="Password"
                secureTextEntry
                value={value}
                onChangeText={onChange}
                error={errors.password?.message}
              />
            )}
          />

          <Text className="text-right text-doodle-maroon mb-4">Forgot password?</Text>

          {error ? (
            <Text className="text-red-500 text-center mb-2">
              {'data' in error ? (error.data as any)?.error?.message : 'Something went wrong'}
            </Text>
          ) : null}

          <PrimaryButton label="Log in" onPress={handleSubmit(onSubmit)} loading={isLoading} />

          <View className="mt-4">
            <LinkText prompt="Don't have an account?" actionLabel="Sign up" onPress={() => navigation.navigate('SignUp')} />
          </View>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}
