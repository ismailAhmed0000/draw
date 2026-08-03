import React from 'react';
import { View, ActivityIndicator } from 'react-native';
import { useAppSelector } from '../store/hooks';
import AuthStack from './AuthStack';
import MainTabs from './MainTabs';

export default function RootNavigator() {
  const status = useAppSelector((s) => s.auth.status);

  if (status === 'booting') {
    return (
      <View className="flex-1 items-center justify-center bg-doodle-cream">
        <ActivityIndicator size="large" color="#8B2A2A" />
      </View>
    );
  }

  return status === 'authenticated' ? <MainTabs /> : <AuthStack />;
}
