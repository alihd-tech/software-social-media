import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { SessionProvider } from '../src/session';
export default function Layout(){
 return <SafeAreaProvider><SessionProvider><Stack screenOptions={{headerShown:false}}/><StatusBar style="auto"/></SessionProvider></SafeAreaProvider>;
}
