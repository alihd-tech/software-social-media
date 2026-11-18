import React,{useEffect,useState} from 'react';
import {ActivityIndicator,Linking,ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useLocalSearchParams,useRouter} from 'expo-router';
import {useSession} from '../../src/session';
import {api,type SoftwareProduct} from '../../src/api';
import {Button,styles,useTheme} from '../../src/ui';

export default function SoftwareProfile(){
 const t=useTheme(),router=useRouter(),session=useSession(),{handle}=useLocalSearchParams<{handle:string}>();
 const [p,setProduct]=useState<SoftwareProduct|null>(null),[loading,setLoading]=useState(true),[error,setError]=useState(''),[reload,setReload]=useState(0);
 useEffect(()=>{let live=true;setLoading(true);setError('');setProduct(null);if(!handle){setLoading(false);return;}
 api.publicSoftware(handle).then(v=>{if(live)setProduct(v);}).catch(e=>{if(live)setError(e instanceof Error?e.message:'Could not load profile');}).finally(()=>{if(live)setLoading(false);});return()=>{live=false;};},[handle,reload]);
 async function open(url:string){try{if(!url.startsWith('https://'))throw new Error('Unsupported link');await Linking.openURL(url);}catch{setError('Unable to open the external link.');}}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView contentContainerStyle={{padding:24}}><View style={{maxWidth:760,width:'100%',alignSelf:'center',gap:20}}>
 <Button title="Software directory" secondary onPress={()=>router.replace('/software')}/>
 {loading?<ActivityIndicator color={t.accent}/>:!p?<><Text style={{color:t.ink,fontSize:24,fontWeight:'700'}}>Software unavailable</Text><Button title="Retry" secondary onPress={()=>setReload(x=>x+1)}/></>:<>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><View style={{width:72,height:72,borderRadius:20,backgroundColor:t.accent,justifyContent:'center',alignItems:'center'}}><Text style={{color:t.onAccent,fontSize:32,fontWeight:'800'}}>{p.displayName.slice(0,2).toUpperCase()}</Text></View>
 <Text style={{color:t.muted,fontSize:12,fontWeight:'700',letterSpacing:1.5}}>SOFTWARE / {p.category.toUpperCase()}</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800',letterSpacing:-1.3}}>{p.displayName}</Text>
 <Text style={{color:t.muted}}>@{p.handle}</Text><Text style={{color:t.ink,fontSize:19,lineHeight:27}}>{p.tagline}</Text>
 {session.token&&session.me?.activeIdentityId!==p.id?<Button title="Follow product" secondary onPress={()=>{void api.follow(session.token!,p.id,true).then(()=>setError('Following this product.')).catch(e=>setError(e.message));}}/>:null}
 <Button title="Reviews, ratings and alternatives" secondary onPress={()=>router.push({pathname:'/reputation/[handle]',params:{handle:p.handle}})}/>
 <Button title="Release history" secondary onPress={()=>router.push({pathname:'/releases/[handle]',params:{handle:p.handle}})}/>
 {p.websiteUrl?<Button title="Visit official website" onPress={()=>void open(p.websiteUrl)}/>:null}
 {p.repositoryUrl?<Button title="Source repository" secondary onPress={()=>void open(p.repositoryUrl)}/>:null}
 {p.documentationUrl?<Button title="Documentation" secondary onPress={()=>void open(p.documentationUrl)}/>:null}
 </View>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>About</Text><Text style={{color:t.ink,lineHeight:25}}>{p.description||p.bio||'No description provided.'}</Text>
 {p.license?<Text style={{color:t.muted}}>License: {p.license}</Text>:null}
 {([['Technologies',p.technologies],['Platforms',p.platforms]] as const).map(([label,items])=>items.length>0&&<View key={label} style={{gap:8}}><Text style={{color:t.muted,fontWeight:'600'}}>{label}</Text><View style={{flexDirection:'row',flexWrap:'wrap',gap:8}}>{items.map(item=><View key={item} style={{borderColor:t.line,borderWidth:1,borderRadius:20,paddingHorizontal:12,paddingVertical:6}}><Text style={{color:t.ink}}>{item}</Text></View>)}</View></View>)}
 </View>
 {(p.logoUrl||p.coverUrl||p.screenshots.length>0)?<View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>Media</Text><Text style={{color:t.muted}}>External media supplied by the maintainer. Links open only when selected.</Text>{p.logoUrl?<Button title="View logo" secondary onPress={()=>void open(p.logoUrl)}/>:null}{p.coverUrl?<Button title="View cover" secondary onPress={()=>void open(p.coverUrl)}/>:null}{p.screenshots.map((v,i)=><Button key={v} title={'View screenshot '+(i+1)} secondary onPress={()=>void open(v)}/>)}</View>:null}
 <Text style={{color:t.muted,fontSize:12}}>Product claims and external links have not been independently verified.</Text>
 </>}
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 </View></ScrollView></SafeAreaView>;
}
