import React,{useEffect,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type SessionInfo} from '../src/api';
import {useSession} from '../src/session';
import {Button,Field,styles,useTheme} from '../src/ui';
export default function Security(){
 const t=useTheme(),s=useSession(),router=useRouter();
 const [sessions,setSessions]=useState<SessionInfo[]>([]),[old,setOld]=useState(''),[next,setNext]=useState(''),[confirm,setConfirm]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('');
 useEffect(()=>{let live=true;setSessions([]);if(s.token)api.sessions(s.token).then(v=>{if(live)setSessions(v);}).catch(e=>{if(live)setError(e.message);});return()=>{live=false;};},[s.token]);
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');setNotice('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:24}}><View style={{width:'100%',maxWidth:720,alignSelf:'center',gap:16}}>
 <Button title="Workspace" secondary disabled={busy} onPress={()=>router.replace('/')}/><Text style={{color:t.muted,fontWeight:'700'}}>ACCOUNT / SECURITY</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>Security and sessions</Text>
 {!s.token?<Text style={{color:t.muted}}>Sign in to manage security.</Text>:<>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>Active sessions</Text>{sessions.map(v=><View key={v.id} style={{gap:4,borderBottomWidth:1,borderColor:t.line,paddingBottom:10}}><Text style={{color:t.ink,fontWeight:'600'}}>{v.current?'Current session':'Other session'}</Text><Text style={{color:t.muted}}>Created {new Date(v.createdAt).toLocaleString()}</Text><Text style={{color:t.muted}}>Expires {new Date(v.expiresAt).toLocaleString()}</Text></View>)}
 <Button title="Refresh sessions" secondary disabled={busy} onPress={()=>void run(async()=>{setSessions(await api.sessions(s.token!));})}/><Button title="Sign out other sessions" disabled={busy||sessions.filter(x=>!x.current).length===0} onPress={()=>void run(async()=>{await api.revokeOthers(s.token!);setSessions(await api.sessions(s.token!));setNotice('Other sessions revoked.');})}/></View>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>Change password</Text><Text style={{color:t.muted}}>Changing your password signs out all sessions. Use a unique password of at least 12 characters (maximum 72 UTF-8 bytes).</Text><Field label="Current password" value={old} onChangeText={setOld} secureTextEntry autoCapitalize="none"/><Field label="New password" value={next} onChangeText={setNext} secureTextEntry autoCapitalize="none"/><Field label="Confirm new password" value={confirm} onChangeText={setConfirm} secureTextEntry autoCapitalize="none"/><Button title="Change password and sign out" disabled={busy||!old||next.length<12||next!==confirm||next===old} onPress={()=>void run(async()=>{await api.changePassword(s.token!,old,next);setOld('');setNext('');setConfirm('');await s.signOut();router.replace('/');})}/></View></>}
 {!!notice&&<Text style={{color:t.ink}}>{notice}</Text>}{!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}</View></ScrollView></SafeAreaView>;
}
