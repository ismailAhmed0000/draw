import React from 'react';
import { Modal, View, Text, TouchableOpacity } from 'react-native';
import { useAppDispatch } from '../store/hooks';
import { useLogoutMutation } from '../store/api/authEndpoints';
import { loggedOut } from '../store/authSlice';
import { getRefreshToken, clearRefreshToken } from '../lib/secureStorage';

interface Props {
  visible: boolean;
  onClose: () => void;
}

export default function ActionMenu({ visible, onClose }: Props) {
  const dispatch = useAppDispatch();
  const [logout] = useLogoutMutation();

  async function handleLogout() {
    const refreshToken = await getRefreshToken();
    if (refreshToken) {
      try {
        await logout({ refresh_token: refreshToken }).unwrap();
      } catch {
        // best-effort — log out locally regardless of network outcome
      }
    }
    await clearRefreshToken();
    dispatch(loggedOut());
    onClose();
  }

  return (
    <Modal
      visible={visible}
      transparent
      animationType="fade"
      onRequestClose={onClose}
    >
      <TouchableOpacity
        className="flex-1 bg-black/30"
        activeOpacity={1}
        onPress={onClose}
      >
        <View className="absolute top-16 right-4 bg-white rounded-xl shadow-lg py-2 w-40">
          <TouchableOpacity onPress={handleLogout} className="px-4 py-3">
            <Text className="text-doodle-maroon font-semibold">Log out</Text>
          </TouchableOpacity>
        </View>
      </TouchableOpacity>
    </Modal>
  );
}
