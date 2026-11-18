import React,{useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useLocalSearchParams,useRouter} from 'expo-router';
import {api,type DiscoveryItem,type RelatedProduct} from '../../src/api';
import {useSession} from '../../src/session';
import {Button,Field,styles,useTheme} from '../../src/ui';
export default function Relationships(){
 const t=useTheme(),s=useSession(),router=useRouter(),{id}=useLocalSearchParams<{id:string}>();
 const profile=s.me?.identities.find(x=>x.id===id&&x.kind==='software'),allowed=profile?.role==='owner'||profile?.role==='admin';
 const [q,setQ]=useState(''),[items,setItems]=useState<DiscoveryItem[]>([]),[links,setLinks]=useState<RelatedProduct[]>([]),[kind,setKind]=useState<'alternative'|'integration'|'related'>('related'),[busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('');
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');setNotice('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 async function load(){if(s.token)setLinks(await api.managedRelationships(s.token,id));}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:760,alignSelf:'center',gap:16}}>
 <Button title="Workspace" secondary disabled={busy} onPress={()=>router.replace('/')}/><Text style={{color:t.muted,fontWeight:'700'}}>PRODUCT / RELATIONSHIPS</Text><Text style={{color:t.ink,fontSize:34,fontWeight:'800'}}>{profile?.displayName||'Product relationships'}</Text>
 {!allowed?<Text style={{color:t.muted}}>An owner or admin role is required.</Text>:<>
 <Text style={{color:t.muted,lineHeight:22}}>List alternatives, integrations and related software. These are directional, maintainer-submitted claims, not verified partnerships.</Text>
 <Button title="Load existing relationships" secondary disabled={busy} onPress={()=>void run(load)}/>
 {links.map(p=><View key={p.id+':'+p.kind} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.ink,fontWeight:'700'}}>{p.displayName} · {p.kind}</Text><Button title="Remove relationship" secondary disabled={busy} onPress={()=>void run(async()=>{await api.setRelationship(s.token!,id,p.id,p.kind as 'alternative'|'integration'|'related',false);await load();})}/></View>)}
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Field label="Search published software" value={q} onChangeText={setQ} maxLength={100}/><Button title="Search" disabled={busy} onPress={()=>void run(async()=>{setItems((await api.discover({q,category:'',technology:'',platform:'',sort:'recent'})).filter(x=>x.id!==id));})}/><View style={{flexDirection:'row',gap:8,flexWrap:'wrap'}}>{(['alternative','integration','related'] as const).map(k=><Button key={k} title={k} secondary={k!==kind} disabled={busy} onPress={()=>setKind(k)}/>)}</View></View>
 {items.map(p=><View key={p.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>{p.displayName}</Text><Text style={{color:t.muted}}>{p.tagline}</Text><Button title={'Add '+kind} secondary disabled={busy} onPress={()=>void run(async()=>{await api.setRelationship(s.token!,id,p.id,kind,true);await load();setNotice('Relationship saved.');})}/></View>)}</>}
 {!!notice&&<Text style={{color:t.ink}}>{notice}</Text>}{!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}</View></ScrollView></SafeAreaView>;
}
