import React from 'react';
import { View, TouchableOpacity, Text } from 'react-native';
import { BottomTabBarProps } from '@react-navigation/bottom-tabs';

const TAB_ICON: Record<string, string> = {
  Calendar: '▦',
  Doodle: '≡',
};

export default function PillTabSwitcher({ state, navigation }: BottomTabBarProps) {
  return (
    <View className="flex-row px-4 pb-6 pt-2 gap-3 bg-doodle-header">
      {state.routes.map((route, index) => {
        const focused = state.index === index;
        return (
          <TouchableOpacity
            key={route.key}
            testID={`tab-${route.name.toLowerCase()}`}
            onPress={() => navigation.navigate(route.name)}
            className={`flex-1 rounded-full py-4 items-center ${focused ? 'bg-doodle-maroon' : 'bg-doodle-pink'}`}
          >
            <Text className={focused ? 'text-white text-lg' : 'text-doodle-maroon text-lg'}>
              {TAB_ICON[route.name]}
            </Text>
          </TouchableOpacity>
        );
      })}
    </View>
  );
}
