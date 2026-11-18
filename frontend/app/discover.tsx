import React,{useEffect,useRef,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type DiscoveryItem,type Collection,type Category} from '../src/api';
import {useSession} from '../src/session';
import {Button,Field,styles,useTheme} from '../src/ui';
export default function Discover(){
 const t=useTheme(),router=useRouter(),s=useSession();
 const [q,setQ]=useState(''),[category,setCategory]=useState(''),[technology,setTechnology]=useState(''),[platform,setPlatform]=useState(''),[sort,setSort]=useState<'recent'|'trending'|'popular'>('trending');
 const [items,setItems]=useState<DiscoveryItem[]>([]),[categories,setCategories]=useState<Category[]>([]),[collections,setCollections]=useState<Collection[]>([]),[selected,setSelected]=useState(''),[saved,setSaved]=useState<DiscoveryItem[]>([]),[name,setName]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState('');
 const seq=useRef(0);
 async function search(overrides:Partial<{q:string;category:string;technology:string;platform:string;sort:typeof sort}>={}){
  const n=++seq.current;setBusy(true);setError('');
  try{const result=await api.discover({q,category,technology,platform,sort,...overrides});if(n===seq.current)setItems(result);}catch(e){if(n===seq.current)setError(e instanceof Error?e.message:'Search failed');}finally{if(n===seq.current)setBusy(false);}
 }
 useEffect(()=>{void search();api.categories().then(setCategories).catch(()=>{});return()=>{seq.current++;};},[]);
 useEffect(()=>{let live=true;setCollections([]);setSelected('');setSaved([]);if(s.token)api.collections(s.token).then(v=>{if(live)setCollections(v);}).catch(e=>{if(live)setError(e.message);});return()=>{live=false;};},[s.token]);
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 async function openCollection(id:string){if(!s.token)return;const v=await api.collectionItems(s.token,id);setSelected(id);setSaved(v);}
 function card(p:DiscoveryItem,inCollection=false){return <View key={p.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted,fontSize:12,fontWeight:'700'}}>{p.category.toUpperCase()}</Text><Text style={[styles.sectionTitle,{color:t.ink}]}>{p.displayName}</Text><Text style={{color:t.muted}}>@{p.handle}</Text><Text style={{color:t.ink,lineHeight:22}}>{p.tagline}</Text><Text style={{color:t.muted}}>{p.followers} followers · {p.trendingScore} weekly activity score</Text>{p.technologies.length>0&&<Text style={{color:t.muted}}>{p.technologies.join(' · ')}</Text>}
 <Button title="View product" secondary disabled={busy} onPress={()=>router.push({pathname:'/software/[handle]',params:{handle:p.handle}})}/>
 {s.token&&selected&&<Button title={inCollection?'Remove from collection':saved.some(x=>x.id===p.id)?'Already saved':'Save to selected collection'} secondary disabled={busy||(!inCollection&&saved.some(x=>x.id===p.id))} onPress={()=>void run(async()=>{await api.saveCollectionItem(s.token!,selected,p.id,!inCollection);await openCollection(selected);setCollections(await api.collections(s.token!));})}/>}</View>;}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:760,alignSelf:'center',gap:16}}>
 <Button title="Home" secondary disabled={busy} onPress={()=>router.replace('/')}/><Text style={{color:t.muted,fontWeight:'700',letterSpacing:1.6}}>SOFTWARE / DISCOVERY</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>Find your next tool.</Text>
 {s.token&&<Button title="Recommended for you" secondary onPress={()=>router.push('/recommendations')}/>}
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Field label="Search software" value={q} onChangeText={setQ} maxLength={100}/><Field label="Category" value={category} onChangeText={setCategory} maxLength={60}/><View style={{flexDirection:'row',gap:6,flexWrap:'wrap'}}>{categories.slice(0,12).map(c=><Button key={c.name} title={c.name+' ('+c.count+')'} secondary={category!==c.name} disabled={busy} onPress={()=>{setCategory(c.name);void search({category:c.name});}}/>)}</View><Field label="Technology" value={technology} onChangeText={setTechnology} maxLength={60}/><Field label="Platform" value={platform} onChangeText={setPlatform} maxLength={60}/><View style={{flexDirection:'row',gap:8,flexWrap:'wrap'}}>{(['trending','recent','popular'] as const).map(v=><Button key={v} title={v} secondary={sort!==v} disabled={busy} onPress={()=>{setSort(v);void search({sort:v});}}/>)}</View><Button title="Search" disabled={busy} onPress={()=>void search()}/><Button title="Clear filters" secondary disabled={busy} onPress={()=>{setQ('');setCategory('');setTechnology('');setPlatform('');void search({q:'',category:'',technology:'',platform:''});}}/></View>
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 {s.token&&<View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>Private collections</Text><Field label="New collection name" value={name} onChangeText={setName} maxLength={80}/><Button title="Create collection" disabled={busy||!name.trim()} onPress={()=>void run(async()=>{await api.createCollection(s.token!,name);setCollections(await api.collections(s.token!));setName('');})}/>
 {collections.map(c=><Button key={c.id} title={c.name+' · '+c.count} secondary={selected!==c.id} disabled={busy} onPress={()=>void run(()=>openCollection(c.id))}/>)}
 {selected!==''&&<><Text style={{color:t.muted}}>Selected collection · save software from the results below.</Text>{saved.map(p=>card(p,true))}<Button title="Close collection" secondary disabled={busy} onPress={()=>{setSelected('');setSaved([]);}}/><Button title="Delete selected collection" secondary disabled={busy} onPress={()=>void run(async()=>{await api.deleteCollection(s.token!,selected);setSelected('');setSaved([]);setCollections(await api.collections(s.token!));})}/></>}</View>}
 <Text style={[styles.sectionTitle,{color:t.ink}]}>Results</Text><Text style={{color:t.muted}}>Up to 50 published products. Trending reflects activity over seven days.</Text>{items.map(p=>card(p))}{!busy&&items.length===0&&<Text style={{color:t.muted}}>No matching software.</Text>}
 </View></ScrollView></SafeAreaView>;
}
