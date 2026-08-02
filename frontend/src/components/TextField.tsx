import React from 'react';
import { TextInput, TextInputProps, View, Text } from 'react-native';

interface Props extends TextInputProps {
  error?: string;
}

export default function TextField({ error, ...inputProps }: Props) {
  return (
    <View className="w-full mb-3">
      <TextInput
        placeholderTextColor="#9a8f86"
        className={`w-full rounded-2xl border px-4 py-4 text-base bg-white ${error ? 'border-red-500' : 'border-doodle-outline'}`}
        {...inputProps}
      />
      {error ? <Text className="text-red-500 text-xs mt-1">{error}</Text> : null}
    </View>
  );
}
