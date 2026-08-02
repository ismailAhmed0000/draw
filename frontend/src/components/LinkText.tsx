import React from 'react';
import { Text } from 'react-native';

interface Props {
  prompt: string;
  actionLabel: string;
  onPress: () => void;
}

export default function LinkText({ prompt, actionLabel, onPress }: Props) {
  return (
    <Text className="text-center text-gray-600">
      {prompt}{' '}
      <Text onPress={onPress} className="text-doodle-maroon font-bold">
        {actionLabel}
      </Text>
    </Text>
  );
}
