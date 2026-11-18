import React,{useState} from 'react';
import {useRouter} from 'expo-router';
import {ActivityIndicator,KeyboardAvoidingView,Platform,ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {api,type Profile} from '../src/api';
import {useSession} from '../src/session';
import {Button,Field,styles,useTheme} from '../src/ui';

export default function Home(){
 const t=useTheme(),s=useSession(),router=useRouter();
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><KeyboardAvoidingView style={{flex:1}} behavior={Platform.OS==='ios'?'padding':undefined}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:24,flexGrow:1}}><View style={{width:'100%',maxWidth:640,alignSelf:'center',gap:24}}>
 <View style={{gap:8,paddingVertical:12}}><Text style={{color:t.muted,fontWeight:'700',letterSpacing:1.8,fontSize:12}}>SOFTWARE / SOCIAL</Text><Text style={{color:t.ink,fontSize:38,lineHeight:43,fontWeight:'800',letterSpacing:-1.8}}>Software has a voice.</Text><Text style={{color:t.muted,fontSize:16,lineHeight:23}}>A home for products, people and the teams building what comes next.</Text></View>
 <Button title="Explore software" secondary onPress={()=>router.push('/discover')}/>
 <Button title="Activity feed" secondary onPress={()=>router.push('/feed')}/>
 <Button title="Communities" secondary onPress={()=>router.push('/communities')}/>
 <Button title="Messages" secondary onPress={()=>router.push('/messages')}/>
 <Button title="Notifications" secondary onPress={()=>router.push('/notifications')}/>
 {s.loading?<ActivityIndicator color={t.accent}/>:s.token?(s.me?<Workspace/>:<View style={styles.stack}><Text style={{color:t.danger}}>{s.error}</Text><Button title="Retry" onPress={()=>{void s.refresh().catch(()=>{});}}/><Button title="Sign out" secondary onPress={()=>{void s.signOut().catch(()=>{});}}/></View>):<Auth/>}
 </View></ScrollView></KeyboardAvoidingView></SafeAreaView>;
}
function Auth(){
 const t=useTheme(),s=useSession();
 const [register,setRegister]=useState(true),[email,setEmail]=useState(''),[password,setPassword]=useState(''),[handle,setHandle]=useState(''),[name,setName]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState('');
 async function submit(){setBusy(true);setError('');try{const v=register?await api.register({email,password,handle:handle.trim(),displayName:name.trim()}):await api.login({email,password});await s.signIn(v.token);setPassword('');}catch(e){setError(e instanceof Error?e.message:'Unable to continue');}finally{setBusy(false);}}
 return <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>{register?'Create your account':'Welcome back'}</Text>
 {register&&<><Field label="Display name" value={name} onChangeText={setName} maxLength={80}/><Field label="Handle" value={handle} onChangeText={setHandle} autoCapitalize="none" autoCorrect={false} placeholder="your_name" maxLength={30}/></>}
 <Field label="Email" value={email} onChangeText={setEmail} keyboardType="email-address" autoCapitalize="none" autoCorrect={false}/>
 <Field label="Password" value={password} onChangeText={setPassword} secureTextEntry placeholder={register?'At least 12 characters':undefined}/>
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 <Button title={busy?'Please wait…':register?'Create account':'Sign in'} disabled={busy} onPress={()=>void submit()}/>
 <Button title={register?'Already registered? Sign in':'New here? Create an account'} secondary disabled={busy} onPress={()=>{setRegister(!register);setError('');}}/>
 </View>;
}
function Workspace(){
 const t=useTheme(),s=useSession(),router=useRouter();
 const [kind,setKind]=useState<'software'|'organization'>('software'),[handle,setHandle]=useState(''),[name,setName]=useState(''),[bio,setBio]=useState(''),[editing,setEditing]=useState<Profile|null>(null),[busy,setBusy]=useState(false),[error,setError]=useState('');
 const active=s.me?.identities.find(i=>i.id===s.me?.activeIdentityId);
 async function perform(fn:()=>Promise<void>){setBusy(true);setError('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 function reset(){setEditing(null);setName('');setHandle('');setBio('');}
 function submit(){void perform(async()=>{if(!s.token)return;if(editing){await api.edit(s.token,editing.id,{displayName:name.trim(),bio});}else{await api.create(s.token,{kind,handle:handle.trim(),displayName:name.trim(),bio});}reset();await s.refresh();});}
 return <View style={styles.stack}>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted,fontSize:12,fontWeight:'700'}}>ACTIVE IDENTITY</Text><Text style={[styles.sectionTitle,{color:t.ink}]}>{active?.displayName||'Your identity'}</Text><Text style={{color:t.muted}}>@{active?.handle} · {active?.kind}</Text>{!!active?.bio&&<Text style={{color:t.ink}}>{active.bio}</Text>}<Button secondary title="Sign out" disabled={busy} onPress={()=>void perform(s.signOut)}/></View>
 <Button title="Security and sessions" secondary onPress={()=>router.push('/security')}/>
 <Button title="Moderation" secondary onPress={()=>router.push('/moderation')}/>
 <Text style={[styles.sectionTitle,{color:t.ink}]}>Your identities</Text>
 {s.me?.identities.map(p=><View key={p.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted,fontSize:12,fontWeight:'700'}}>{p.kind.toUpperCase()} · {p.role}{p.id===active?.id?' · ACTIVE':''}</Text><Text style={{color:t.ink,fontSize:18,fontWeight:'700'}}>{p.displayName}</Text><Text style={{color:t.muted}}>@{p.handle}</Text>
 {p.id!==active?.id&&<Button title="Switch identity" disabled={busy} secondary onPress={()=>void perform(async()=>{if(s.token){await api.activate(s.token,p.id);await s.refresh();}})}/>}
 {p.kind==='software'&&<Button title="Product studio" secondary disabled={busy} onPress={()=>router.push({pathname:'/manage-software/[id]',params:{id:p.id}})}/>}
 {p.kind==='software'&&<Button title="Releases and community" secondary disabled={busy} onPress={()=>router.push({pathname:'/lifecycle/[id]',params:{id:p.id}})}/>}
 {p.kind==='software'&&(p.role==='owner'||p.role==='admin')&&<Button title="Product relationships" secondary disabled={busy} onPress={()=>router.push({pathname:'/relationships/[id]',params:{id:p.id}})}/>}
 {p.role!=='viewer'&&<Button title="Edit profile" disabled={busy} secondary onPress={()=>{setEditing(p);setName(p.displayName);setBio(p.bio);}}/>}</View>)}
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>{editing?'Edit profile':'Create an identity'}</Text>
 {!editing&&<><View style={{flexDirection:'row',gap:8,flexWrap:'wrap'}}><Button title="Software" secondary={kind!=='software'} disabled={busy} onPress={()=>setKind('software')}/><Button title="Organization" secondary={kind!=='organization'} disabled={busy} onPress={()=>setKind('organization')}/></View><Field label="Handle" value={handle} onChangeText={setHandle} autoCapitalize="none" autoCorrect={false} maxLength={30}/></>}
 <Field label="Display name" value={name} onChangeText={setName} maxLength={80}/><Field label="Bio" value={bio} onChangeText={setBio} multiline maxLength={500}/>
 <Button title={busy?'Saving…':editing?'Save profile':'Create identity'} disabled={busy} onPress={submit}/>
 {editing&&<Button title="Cancel" secondary disabled={busy} onPress={reset}/>}
 </View>
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 </View>;
}
