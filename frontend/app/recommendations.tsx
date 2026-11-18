import React,{useEffect,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type Recommendation} from '../src/api';
import {useSession} from '../src/session';
import {Button,styles,useTheme} from '../src/ui';
export default function Recommendations(){
 const t=useTheme(),s=useSession(),router=useRouter();
 const [items,setItems]=useState<Recommendation[]>([]),[busy,setBusy]=useState(false),[error,setError]=useState('');
 useEffect(()=>{let live=true;setItems([]);setError('');setBusy(false);if(s.token){setBusy(true);api.recommendations(s.token).then(v=>{if(live)setItems(v);}).catch(e=>{if(live)setError(e.message);}).finally(()=>{if(live)setBusy(false);});}return()=>{live=false;};},[s.token,s.me?.activeIdentityId]);
 async function load(){if(!s.token)return;setBusy(true);setError('');try{setItems(await api.recommendations(s.token));}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:760,alignSelf:'center',gap:16}}>
 <Button title="Discover" secondary onPress={()=>router.replace('/discover')}/><Text style={{color:t.muted,fontWeight:'700',letterSpacing:1.5}}>SOFTWARE / FOR YOU</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>Your next favorite tool.</Text><Text style={{color:t.muted,lineHeight:22}}>Recommendations use your followed, saved and endorsed software, product relationships and community ratings. No advertising or external AI service.</Text>
 {!s.token?<Text style={{color:t.muted}}>Sign in to see recommendations.</Text>:<><Button title="Refresh recommendations" secondary disabled={busy} onPress={()=>void load()}/>{items.map(p=><View key={p.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted,fontSize:12,fontWeight:'700'}}>{p.category.toUpperCase()}</Text><Text style={[styles.sectionTitle,{color:t.ink}]}>{p.displayName}</Text><Text style={{color:t.ink}}>{p.tagline}</Text><Text style={{color:t.muted}}>{p.reviewCount?p.rating.toFixed(1)+' / 5 · '+p.reviewCount+' reviews':'Not rated yet'}</Text><Text style={{color:t.muted}}>{p.reason}</Text><Button title="View product" secondary onPress={()=>router.push({pathname:'/software/[handle]',params:{handle:p.handle}})}/></View>)}{!busy&&!items.length&&!error&&<Text style={{color:t.muted}}>No additional published products to suggest yet.</Text>}</>}
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}</View></ScrollView></SafeAreaView>;
}
