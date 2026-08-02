import React from 'react';
import { Text, View } from 'react-native';

interface Props {
  size?: 'lg' | 'sm';
  subtitle?: string;
}

export default function DoodleWordmark({ size = 'lg', subtitle }: Props) {
  return (
    <View className="items-center">
      <Text className={`font-script text-doodle-maroon ${size === 'lg' ? 'text-6xl' : 'text-4xl'}`}>
        doodle
      </Text>
      {subtitle ? <Text className="font-serifItalic text-gray-500 mt-1">{subtitle}</Text> : null}
    </View>
  );
}
