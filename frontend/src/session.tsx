import React, { createContext, useContext, useEffect, useState, type ReactNode } from 'react';
import { Platform } from 'react-native';
import * as SecureStore from 'expo-secure-store';
import { api, ApiError, type Me } from './api';

const key = 'software-social-session';
type Context = {token:string|null;me:Me|null;loading:boolean;error:string;signIn:(token:string)=>Promise<void>;signOut:()=>Promise<void>;refresh:()=>Promise<void>};
const SessionContext = createContext<Context|null>(null);
const read = () => Platform.OS === 'web' ? Promise.resolve(null) : SecureStore.getItemAsync(key);
const save = (token:string) => Platform.OS === 'web' ? Promise.resolve() : SecureStore.setItemAsync(key,token);
const remove = () => Platform.OS === 'web' ? Promise.resolve() : SecureStore.deleteItemAsync(key);
export function SessionProvider({children}:{children:ReactNode}) {
  const [token,setToken] = useState<string|null>(null);
  const [me,setMe] = useState<Me|null>(null);
  const [loading,setLoading] = useState(true);
  const [error,setError] = useState('');
  useEffect(()=>{
    let live = true;
    (async()=>{
      let stored:string|null=null;
      try {
        stored=await read();
        if(stored){ const profile=await api.me(stored); if(live){setToken(stored);setMe(profile);} }
      } catch(e) {
        if(e instanceof ApiError && e.status===401) await remove().catch(()=>{});
        else if(live) {setToken(stored);setError('Could not restore session. Check your connection and retry.');}
      } finally {if(live)setLoading(false);}
    })();
    return ()=>{live=false;};
  },[]);
  const clear = async()=>{await remove();setToken(null);setMe(null);setError('');};
  const signIn = async(value:string)=>{const profile=await api.me(value);await save(value);setToken(value);setMe(profile);setError('');};
  const refresh = async()=>{if(token){try{setMe(await api.me(token));setError('');}catch(e){if(e instanceof ApiError&&e.status===401){await clear();}else{setError('Could not refresh session.');throw e;}}}};
  const signOut = async()=>{if(token){try{await api.logout(token);}catch(e){if(!(e instanceof ApiError&&e.status===401))throw e;}}await clear();};
  return <SessionContext.Provider value={{token,me,loading,error,signIn,signOut,refresh}}>{children}</SessionContext.Provider>;
}
export function useSession(){const ctx=useContext(SessionContext);if(!ctx)throw new Error('SessionProvider missing');return ctx;}
