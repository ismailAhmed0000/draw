import React from 'react';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import DoodleScreen from '../screens/Doodle/DoodleScreen';
import CalendarScreen from '../screens/Calendar/CalendarScreen';
import PillTabSwitcher from '../components/PillTabSwitcher';
import { MainTabParamList } from './types';

const Tab = createBottomTabNavigator<MainTabParamList>();

export default function MainTabs() {
  return (
    <Tab.Navigator screenOptions={{ headerShown: false }} tabBar={(props) => <PillTabSwitcher {...props} />}>
      <Tab.Screen name="Doodle" component={DoodleScreen} />
      <Tab.Screen name="Calendar" component={CalendarScreen} />
    </Tab.Navigator>
  );
}
