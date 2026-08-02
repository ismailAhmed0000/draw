import React from 'react';
import { Text, TouchableOpacity, ActivityIndicator } from 'react-native';

interface Props {
  label: string;
  onPress: () => void;
  loading?: boolean;
}

export default function PrimaryButton({ label, onPress, loading }: Props) {
  return (
    <TouchableOpacity
      onPress={onPress}
      disabled={loading}
      className={`w-full rounded-full py-4 items-center ${loading ? 'bg-doodle-maroon/50' : 'bg-doodle-maroon'}`}
    >
      {loading ? <ActivityIndicator color="white" /> : <Text className="text-white font-bold text-base">{label}</Text>}
    </TouchableOpacity>
  );
}
