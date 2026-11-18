import React,{useEffect,useState} from 'react';
import {ScrollView,Text,View,Linking} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useLocalSearchParams,useRouter} from 'expo-router';
import {api,type Release} from '../../src/api';
import {Button,styles,useTheme} from '../../src/ui';
export default function Releases(){
 const t=useTheme(),router=useRouter(),{handle}=useLocalSearchParams<{handle:string}>();
 const [items,setItems]=useState<Release[]>([]),[error,setError]=useState(''),[busy,setBusy]=useState(true);
 useEffect(()=>{let live=true;setBusy(true);setError('');setItems([]);if(!handle){setBusy(false);return;}api.publicReleases(handle).then(v=>{if(live)setItems(v);}).catch(e=>{if(live)setError(e.message);}).finally(()=>{if(live)setBusy(false);});return()=>{live=false;};},[handle]);
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView contentContainerStyle={{padding:24}}><View style={{width:'100%',maxWidth:720,alignSelf:'center',gap:16}}>
 <Button title="Product profile" secondary onPress={()=>router.replace({pathname:'/software/[handle]',params:{handle}})}/><Text style={{color:t.muted,fontWeight:'700'}}>@{handle} / RELEASES</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>Version history</Text>
 {items.map(r=><View key={r.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted}}>{r.version} · {r.prerelease?'Pre-release':'Stable'} · {new Date(r.releasedAt).toLocaleDateString()}</Text><Text style={[styles.sectionTitle,{color:t.ink}]}>{r.title}</Text><Text style={{color:t.ink,lineHeight:23}}>{r.notes}</Text><Text style={{color:t.muted}}>{r.source==='github'?'Imported from an unverified public GitHub connection':'Maintainer-submitted release'}</Text>{r.url.startsWith('https://github.com/')&&<Button title="GitHub releases" secondary onPress={()=>void Linking.openURL(r.url).catch(()=>setError('Unable to open link'))}/>}</View>)}
 {busy?<Text style={{color:t.muted}}>Loading…</Text>:!items.length&&!error?<Text style={{color:t.muted}}>No public releases.</Text>:null}{!!error&&<Text style={{color:t.danger}}>{error}</Text>}
 </View></ScrollView></SafeAreaView>;
}
