import React,{useEffect,useState} from 'react';
import {ActivityIndicator,ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useLocalSearchParams,useRouter} from 'expo-router';
import {api,type SoftwareDetails,type SoftwareProduct} from '../../src/api';
import {useSession} from '../../src/session';
import {Button,Field,styles,useTheme} from '../../src/ui';

export default function ManageSoftware(){
 const t=useTheme(),s=useSession(),router=useRouter(),{id}=useLocalSearchParams<{id:string}>();
 const [product,setProduct]=useState<SoftwareProduct|null>(null),[form,setForm]=useState<SoftwareDetails|null>(null),[busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState(''),[reload,setReload]=useState(0);
 const [tech,setTech]=useState(''),[platforms,setPlatforms]=useState(''),[screenshots,setScreenshots]=useState('');
 const role=s.me?.identities.find(i=>i.id===id&&i.kind==='software')?.role;
 const canEdit=role==='owner'||role==='admin'||role==='editor',canPublish=role==='owner'||role==='admin';
 useEffect(()=>{
  let live=true;setProduct(null);setForm(null);setError('');setNotice('');
  if(!s.token||!id||!role)return;
  api.managedSoftware(s.token,id).then(p=>{if(!live)return;const {id:_,handle:__,displayName:___,bio:____,...details}=p;setProduct(p);setForm(details);setTech(p.technologies.join(', '));setPlatforms(p.platforms.join(', '));setScreenshots(p.screenshots.join('\n'));}).catch(e=>{if(live)setError(e instanceof Error?e.message:'Unable to load software');});
  return()=>{live=false;};
 },[s.token,id,role,reload]);
 const fields:{key: keyof Pick<SoftwareDetails,'tagline'|'description'|'category'|'license'|'websiteUrl'|'repositoryUrl'|'documentationUrl'|'logoUrl'|'coverUrl'>;label:string;max:number;multiline?:boolean}[]=[
 {key:'tagline',label:'Tagline',max:120},{key:'description',label:'About the software',max:5000,multiline:true},{key:'category',label:'Category',max:60},{key:'license',label:'License / commercial terms',max:100},{key:'websiteUrl',label:'Official website (HTTPS)',max:2048},{key:'repositoryUrl',label:'Source repository (HTTPS)',max:2048},{key:'documentationUrl',label:'Documentation (HTTPS)',max:2048},{key:'logoUrl',label:'Logo URL (HTTPS)',max:2048},{key:'coverUrl',label:'Cover image URL (HTTPS)',max:2048}];
 async function save(published:boolean){
  if(!form||!s.token||!canEdit||!id||(!canPublish&&published!==form.published))return;
  setBusy(true);setError('');setNotice('');
  try{const p=await api.saveSoftware(s.token,id,{...form,published,technologies:tech.split(','),platforms:platforms.split(','),screenshots:screenshots.split('\n')});const {id:_,handle:__,displayName:___,bio:____,...details}=p;setProduct(p);setForm(details);setTech(p.technologies.join(', '));setPlatforms(p.platforms.join(', '));setScreenshots(p.screenshots.join('\n'));setNotice(p.published?'Published profile saved.':'Draft saved.');}catch(e){setError(e instanceof Error?e.message:'Could not save');}finally{setBusy(false);}
 }
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:24}}><View style={{width:'100%',maxWidth:720,alignSelf:'center',gap:18}}>
 <Button title="Back to workspace" secondary disabled={busy} onPress={()=>router.replace('/')}/>
 <Text style={{color:t.muted,fontWeight:'700',letterSpacing:1.5,fontSize:12}}>SOFTWARE / PRODUCT STUDIO</Text>
 <Text style={{color:t.ink,fontSize:34,fontWeight:'800',letterSpacing:-1.2}}>{product?.displayName||'Software profile'}</Text>
 {product&&<Text style={{color:t.muted}}>@{product.handle} · {product.published?'Published':'Private draft'} · {role}</Text>}
 {s.loading?<ActivityIndicator color={t.accent}/>:!role?<Text style={{color:t.danger}}>Sign in with an authorized software identity.</Text>:!form?(error?<Button title="Retry" onPress={()=>setReload(x=>x+1)}/>:<ActivityIndicator color={t.accent}/>):<>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>Product information</Text>
 {fields.map(f=><Field key={f.key} label={f.label} value={form[f.key]} maxLength={f.max} multiline={f.multiline} editable={canEdit&&!busy} autoCapitalize={f.key.endsWith('Url')?'none':'sentences'} onChangeText={v=>setForm(prev=>prev?{...prev,[f.key]:v}:prev)}/>)}
 <Field label="Technologies (comma separated; up to 20)" value={tech} editable={canEdit&&!busy} onChangeText={setTech}/>
 <Field label="Platforms (comma separated; up to 8)" value={platforms} editable={canEdit&&!busy} onChangeText={setPlatforms}/>
 <Field label="Screenshot URLs (one HTTPS link per line; up to 6)" value={screenshots} multiline editable={canEdit&&!busy} onChangeText={setScreenshots} autoCapitalize="none"/>
 <Text style={{color:t.muted,lineHeight:20}}>Media URLs are external and unverified. A tagline and category are required before publication. Published details are public.</Text>
 {canEdit&&<Button title={busy?'Saving…':form.published?'Save changes':'Save draft'} disabled={busy} onPress={()=>void save(form.published)}/>}
 {canPublish&&<Button title={form.published?'Unpublish profile':'Publish profile'} secondary disabled={busy} onPress={()=>void save(!form.published)}/>}
 {product?.published&&<Button title="View public profile" secondary disabled={busy} onPress={()=>router.push({pathname:'/software/[handle]',params:{handle:product.handle}})}/>}
 </View></>}
 {!!notice&&<Text accessibilityLiveRegion="polite" style={{color:t.ink}}>{notice}</Text>}{!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 </View></ScrollView></SafeAreaView>;
}
