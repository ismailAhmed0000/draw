import React from 'react';
import { TouchableOpacity, Text } from 'react-native';

interface Props {
  icon: string;
  onPress: () => void;
  variant?: 'default' | 'primary';
  disabled?: boolean;
  testID?: string;
}

export default function CircleIconButton({ icon, onPress, variant = 'default', disabled, testID }: Props) {
  return (
    <TouchableOpacity
      testID={testID}
      onPress={onPress}
      disabled={disabled}
      className={`w-12 h-12 rounded-full items-center justify-center ${
        variant === 'primary' ? 'bg-doodle-maroon' : 'bg-white border border-doodle-outline'
      } ${disabled ? 'opacity-50' : ''}`}
    >
      <Text className={variant === 'primary' ? 'text-white text-lg' : 'text-doodle-maroon text-lg'}>{icon}</Text>
    </TouchableOpacity>
  );
}
