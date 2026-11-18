import React,{useEffect,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type IdentityNotification} from '../src/api';
import {useSession} from '../src/session';
import {Button,styles,useTheme} from '../src/ui';
const labels:Record<string,string>={follow:'followed your identity',reaction:'reacted to your post',reply:'replied to your post',mention:'mentioned your identity',release:'announced a release',message:'sent a message',community:'posted a community update'};
export default function Notifications(){
 const t=useTheme(),s=useSession(),router=useRouter(),active=s.me?.identities.find(x=>x.id===s.me?.activeIdentityId),allowed=!!active&&active.role!=='viewer';
 const [items,setItems]=useState<IdentityNotification[]>([]),[cursor,setCursor]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState('');
 useEffect(()=>{let live=true;setItems([]);setCursor('');if(s.token&&allowed)api.notifications(s.token).then(p=>{if(live){setItems(p.items);setCursor(p.nextCursor);}}).catch(e=>{if(live)setError(e.message);});return()=>{live=false;};},[s.token,active?.id,allowed]);
 async function load(after=''){if(!s.token)return;const p=await api.notifications(s.token,after);setItems(old=>after?[...old,...p.items.filter(x=>!old.some(y=>y.id===x.id))]:p.items);setCursor(p.nextCursor);}
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:720,alignSelf:'center',gap:16}}>
 <Button title="Workspace" secondary disabled={busy} onPress={()=>router.replace('/')}/><Text style={{color:t.muted,fontWeight:'700'}}>SOFTWARE / INBOX</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>Notifications</Text>
 {!s.token||!allowed?<Text style={{color:t.muted}}>Sign in with an authorized identity.</Text>:<><Text style={{color:t.muted}}>Updates for @{active?.handle}. Read state is shared across maintainers of this identity.</Text><View style={{flexDirection:'row',gap:8,flexWrap:'wrap'}}><Button title="Refresh" secondary disabled={busy} onPress={()=>void run(()=>load())}/><Button title="Mark all read" disabled={busy} onPress={()=>void run(async()=>{await api.markAllNotifications(s.token!);await load();})}/></View>
 {items.map(n=><View key={n.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted,fontSize:12,fontWeight:'700'}}>{n.read?'READ':'NEW'} · {n.kind.toUpperCase()}</Text><Text style={{color:t.ink,fontSize:16,fontWeight:'600'}}>{n.actorHandle?'@'+n.actorHandle:'An identity'} {labels[n.kind]||'sent an update'}</Text><Text style={{color:t.muted}}>{new Date(n.createdAt).toLocaleString()}</Text>{!n.read&&<Button title="Mark read" secondary disabled={busy} onPress={()=>void run(async()=>{await api.markNotification(s.token!,n.id);setItems(old=>old.map(x=>x.id===n.id?{...x,read:true}:x));})}/>}
 {n.kind==='message'&&<Button title="Messages" secondary onPress={()=>router.push('/messages')}/>}
 {n.kind==='community'&&<Button title="Communities" secondary onPress={()=>router.push('/communities')}/>}</View>)}
 {!items.length&&!error&&<Text style={{color:t.muted}}>No notifications yet.</Text>}{!!cursor&&<Button title="Older notifications" secondary disabled={busy} onPress={()=>void run(()=>load(cursor))}/>}</>}
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}</View></ScrollView></SafeAreaView>;
}
