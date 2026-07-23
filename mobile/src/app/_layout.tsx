import { DarkTheme, DefaultTheme, Stack, ThemeProvider } from 'expo-router';
import { useColorScheme } from 'react-native';
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AnimatedSplashOverlay } from '@/components/animated-icon';
import AppTabs from '@/components/app-tabs';
import { AuthProvider, useAuth } from '@/context/auth-context';
import Login from './login';
import Register from './register';
import { UserRole } from '@/types/types';

const queryClient = new QueryClient();

function RootNavigator() {
  const { user } = useAuth()!;
    return <Stack screenOptions={{ headerShown: false, }}>

      <Stack.Protected guard={!user}>
        <Stack.Screen name='login'/>
        <Stack.Screen name='register'/>
      </Stack.Protected>

      <Stack.Protected guard={!!user && user.role === UserRole.RESTAURANT_OWNER}>
        <Stack.Screen name="(owner)" options={{ animation: 'none' }} />
      </Stack.Protected>

      <Stack.Protected guard={!!user && user.role === UserRole.CUSTOMER}>
        <Stack.Screen name='(customer)' />
      </Stack.Protected>

      <Stack.Protected guard={!!user && user.role === UserRole.DRIVER}>
        <Stack.Screen name='(driver)' />
      </Stack.Protected>

    </Stack>
}

export default function TabLayout() {
  const colorScheme = useColorScheme();
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        {/* <AnimatedSplashOverlay /> */}
        <RootNavigator />
      </AuthProvider>
    </QueryClientProvider>
  );
}
