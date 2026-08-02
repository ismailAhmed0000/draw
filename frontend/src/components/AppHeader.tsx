import React, { useState } from 'react';
import { View, Text, TouchableOpacity } from 'react-native';
import { useNavigation } from '@react-navigation/native';
import ActionMenu from './ActionMenu';

export default function AppHeader() {
  const navigation = useNavigation();
  const [menuVisible, setMenuVisible] = useState(false);

  return (
    <View className="flex-row items-center justify-between px-4 pt-3 pb-2 bg-doodle-header">
      <TouchableOpacity
        testID="back-button"
        onPress={() => navigation.canGoBack() && navigation.goBack()}
        className="w-10 h-10 rounded-full bg-white items-center justify-center"
      >
        <Text className="text-lg">{'\u2039'}</Text>
      </TouchableOpacity>

      <Text className="text-xl font-bold text-black">doodle</Text>

      <TouchableOpacity
        testID="menu-trigger"
        onPress={() => setMenuVisible(true)}
        className="w-10 h-10 rounded-full bg-white items-center justify-center"
      >
        <Text className="text-lg">{'\u2026'}</Text>
      </TouchableOpacity>

      <ActionMenu visible={menuVisible} onClose={() => setMenuVisible(false)} />
    </View>
  );
}
