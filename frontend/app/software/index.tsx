import React,{useEffect,useRef,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type SoftwareProduct} from '../../src/api';
import {Button,styles,useTheme} from '../../src/ui';

export default function Directory(){
 const t=useTheme(),router=useRouter();
 const [items,setItems]=useState<SoftwareProduct[]>([]),[cursor,setCursor]=useState(''),[busy,setBusy]=useState(true),[error,setError]=useState('');
 const live=useRef(false);
 async function load(after:string,active:()=>boolean){
  setBusy(true);setError('');
  try{const page=await api.directory(after);if(!active())return;setItems(old=>after?[...old,...page.items.filter(p=>!old.some(o=>o.id===p.id))]:page.items);setCursor(page.nextCursor);}
  catch(e){if(active())setError(e instanceof Error?e.message:'Could not load directory');}finally{if(active())setBusy(false);}
 }
 useEffect(()=>{live.current=true;let current=true;void load('',()=>current);return()=>{current=false;live.current=false;};},[]);
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView contentContainerStyle={{padding:24}}><View style={{width:'100%',maxWidth:720,alignSelf:'center',gap:16}}>
 <Button title="Home" secondary onPress={()=>router.replace('/')}/>
 <Text style={{color:t.muted,fontSize:12,fontWeight:'700',letterSpacing:1.5}}>SOFTWARE / DIRECTORY</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800',letterSpacing:-1.2}}>Discover software.</Text><Text style={{color:t.muted,lineHeight:22}}>Browse products with published profiles. No ranking or paid placement.</Text>
 {items.map(p=><View key={p.id} style={[styles.card,{borderColor:t.line,backgroundColor:t.card}]}><Text style={{color:t.muted,fontSize:12,fontWeight:'700'}}>{p.category.toUpperCase()}</Text><Text style={[styles.sectionTitle,{color:t.ink}]}>{p.displayName}</Text><Text style={{color:t.muted}}>@{p.handle}</Text><Text style={{color:t.ink}}>{p.tagline}</Text><Button title="View profile" secondary onPress={()=>router.push({pathname:'/software/[handle]',params:{handle:p.handle}})}/></View>)}
 {!busy&&!error&&items.length===0&&<Text style={{color:t.muted}}>No published software yet.</Text>}
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 {busy?<Text style={{color:t.muted}}>Loading…</Text>:<>{(cursor||error)&&<Button title={error?'Retry':'Load more'} onPress={()=>void load(cursor,()=>live.current)}/>}<Button title="Refresh directory" secondary onPress={()=>void load('',()=>live.current)}/></>}
 </View></ScrollView></SafeAreaView>;
}
