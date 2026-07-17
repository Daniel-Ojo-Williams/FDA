import { DarkTheme, DefaultTheme, Stack, ThemeProvider } from 'expo-router';
import { useColorScheme } from 'react-native';
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AnimatedSplashOverlay } from '@/components/animated-icon';
import AppTabs from '@/components/app-tabs';
import { AuthProvider, useAuth } from '@/context/auth-context';
import Login from './login';
import Register from './register';

const queryClient = new QueryClient();

function RootNavigator() {
  const { user } = useAuth()!;
    return <Stack screenOptions={{ headerShown: false, }}>

      <Stack.Protected guard={!user}>
        <Stack.Screen name='login'/>
        <Stack.Screen name='register'/>
      </Stack.Protected>

    </Stack>
}

export default function TabLayout() {
  const colorScheme = useColorScheme();
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <AnimatedSplashOverlay />
        <RootNavigator />
      </AuthProvider>
    </QueryClientProvider>
  );
}
