import React,{useState,useEffect} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type ReportCase} from '../src/api';
import {useSession} from '../src/session';
import {Button,Field,styles,useTheme} from '../src/ui';
export default function Moderation(){
 const t=useTheme(),s=useSession(),router=useRouter();
 const [allowed,setAllowed]=useState(false),[items,setItems]=useState<ReportCase[]>([]),[selected,setSelected]=useState(''),[reason,setReason]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState('');
 useEffect(()=>{let live=true;setAllowed(false);setItems([]);setSelected('');setReason('');if(s.token)api.moderationAccess(s.token).then(async v=>{if(!live)return;setAllowed(v.allowed);if(v.allowed){const rows=await api.moderationReports(s.token!);if(live)setItems(rows);}}).catch(e=>{if(live)setError(e.message);});return()=>{live=false;};},[s.token]);
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:760,alignSelf:'center',gap:16}}>
 <Button title="Workspace" secondary disabled={busy} onPress={()=>router.replace('/')}/><Text style={{color:t.muted,fontWeight:'700'}}>PLATFORM / MODERATION</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>Reported content</Text>
 {!allowed?<Text style={{color:t.muted}}>Platform moderator access required.</Text>:<>
 <Text style={{color:t.muted}}>Resolve reported posts and reviews. Hiding removes content from public surfaces. Every decision records the moderator and reason.</Text><Button title="Refresh queue" secondary disabled={busy} onPress={()=>void run(async()=>{setItems(await api.moderationReports(s.token!));})}/>
 {items.map(v=><View key={v.kind+v.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted,fontWeight:'700'}}>{v.kind.toUpperCase()} · {v.reports} reports</Text><Text style={{color:t.ink,lineHeight:22}}>{v.body}</Text><Text style={{color:t.muted}}>First reported {new Date(v.firstReportedAt).toLocaleString()}</Text>
 {selected===v.kind+v.id?<><Field label="Decision reason" value={reason} onChangeText={setReason} multiline maxLength={500}/>{(['dismiss','hide'] as const).map(action=><Button key={action} title={action==='hide'?'Hide content':'Dismiss reports'} secondary={action==='dismiss'} disabled={busy||!reason.trim()} onPress={()=>void run(async()=>{await api.resolveReport(s.token!,v.kind,v.id,action,reason);setSelected('');setReason('');setItems(await api.moderationReports(s.token!));})}/>)}<Button title="Cancel" secondary onPress={()=>{setSelected('');setReason('');}}/></>:<Button title="Review case" secondary disabled={busy} onPress={()=>{setSelected(v.kind+v.id);setReason('');}}/>}</View>)}
 {!items.length&&<Text style={{color:t.muted}}>No pending reports.</Text>}</>}
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}</View></ScrollView></SafeAreaView>;
}
