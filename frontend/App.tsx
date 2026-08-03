import 'react-native-gesture-handler';
import './global.css';
import React, { useEffect } from 'react';
import { Provider } from 'react-redux';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { NavigationContainer } from '@react-navigation/native';
import { store } from './src/store';
import RootNavigator from './src/navigation/RootNavigator';
import { useAppDispatch } from './src/store/hooks';
import { bootstrapAuth } from './src/store/bootstrapAuth';

function Bootstrapper({ children }: { children: React.ReactNode }) {
  const dispatch = useAppDispatch();
  useEffect(() => {
    dispatch(bootstrapAuth());
  }, [dispatch]);
  return <>{children}</>;
}

export default function App() {
  return (
    <GestureHandlerRootView style={{ flex: 1 }}>
      <Provider store={store}>
        <Bootstrapper>
          <NavigationContainer>
            <RootNavigator />
          </NavigationContainer>
        </Bootstrapper>
      </Provider>
    </GestureHandlerRootView>
  );
}
