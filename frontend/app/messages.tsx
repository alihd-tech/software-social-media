import React,{useEffect,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type Conversation,type DirectMessage,type SocialIdentity} from '../src/api';
import {useSession} from '../src/session';
import {Button,Field,styles,useTheme} from '../src/ui';
export default function Messages(){
 const t=useTheme(),s=useSession(),router=useRouter(),active=s.me?.identities.find(x=>x.id===s.me?.activeIdentityId),allowed=!!active&&active.role!=='viewer';
 const [items,setItems]=useState<Conversation[]>([]),[selected,setSelected]=useState<Conversation|null>(null),[messages,setMessages]=useState<DirectMessage[]>([]),[cursor,setCursor]=useState(''),[query,setQuery]=useState(''),[peers,setPeers]=useState<SocialIdentity[]>([]),[body,setBody]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState('');
 useEffect(()=>{let live=true;setItems([]);setSelected(null);setMessages([]);setPeers([]);setBody('');if(s.token&&allowed)api.conversations(s.token).then(v=>{if(live)setItems(v);}).catch(e=>{if(live)setError(e.message);});return()=>{live=false;};},[s.token,active?.id,allowed]);
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 async function open(c:Conversation,after=''){if(!s.token)return;const p=await api.messages(s.token,c.id,after);setSelected(c);setMessages(old=>after?[...old,...p.items.filter(x=>!old.some(y=>y.id===x.id))]:p.items);setCursor(p.nextCursor);}
 async function refresh(){if(!s.token)return;const next=await api.conversations(s.token);setItems(next);if(selected){const c=next.find(x=>x.id===selected.id);if(c)await open(c);}}
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:760,alignSelf:'center',gap:16}}>
 <Button title="Workspace" secondary disabled={busy} onPress={()=>router.replace('/')}/><Text style={{color:t.muted,fontWeight:'700'}}>SOFTWARE / MESSAGES</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>Conversations</Text>
 {!s.token||!allowed?<Text style={{color:t.muted}}>Sign in with a writable identity to access its inbox.</Text>:<>
 <Text style={{color:t.muted}}>Inbox for @{active?.handle}. Other authorized maintainers of this identity can read its messages. Messages are not end-to-end encrypted.</Text>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Field label="Find a recipient" value={query} onChangeText={setQuery} maxLength={100}/><Button title="Search" secondary disabled={busy} onPress={()=>void run(async()=>{setPeers((await api.socialIdentities(s.token!,query)).filter(x=>x.id!==active?.id));})}/>
 {peers.map(p=><View key={p.id} style={{gap:8}}><Text style={{color:t.ink,fontWeight:'600'}}>{p.displayName} · @{p.handle}</Text><Button title="Start conversation" secondary disabled={busy} onPress={()=>void run(async()=>{await api.startConversation(s.token!,p.id);const next=await api.conversations(s.token!);setItems(next);const c=next.find(x=>x.peerId===p.id);if(c)await open(c);})}/></View>)}</View>
 <Button title="Refresh inbox" secondary disabled={busy} onPress={()=>void run(refresh)}/>
 {items.map(c=><Button key={c.id} title={c.displayName+' · @'+c.handle+(c.blocked?' · Blocked':'')} secondary={selected?.id!==c.id} disabled={busy} onPress={()=>void run(()=>open(c))}/>)}
 {selected&&<View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>@{selected.handle}</Text><Button title="Close conversation" secondary disabled={busy} onPress={()=>{setSelected(null);setMessages([]);setBody('');}}/>
 <Button title={selected.blockedByMe?'Unblock recipient':'Block recipient'} secondary disabled={busy} onPress={()=>void run(async()=>{await api.messageBlock(s.token!,selected.peerId,!selected.blockedByMe);await refresh();})}/>
 {selected.blocked?<Text style={{color:t.muted}}>Messaging is blocked. Existing history remains available.</Text>:<><Field label="Message" value={body} onChangeText={setBody} multiline maxLength={4000} editable={!busy}/><Button title="Send" disabled={busy||!body.trim()} onPress={()=>void run(async()=>{await api.sendMessage(s.token!,selected.id,body);setBody('');await refresh();})}/></>}
 {messages.map(m=><View key={m.id} style={{padding:12,borderRadius:12,borderWidth:1,borderColor:t.line,alignSelf:m.senderId===active?.id?'flex-end':'flex-start',maxWidth:'95%',gap:4}}><Text style={{color:t.muted,fontSize:12}}>{m.senderId===active?.id?'You':'@'+selected.handle} · {new Date(m.createdAt).toLocaleString()}</Text><Text style={{color:t.ink,lineHeight:22}}>{m.body}</Text></View>)}
 {!!cursor&&<Button title="Older messages" secondary disabled={busy} onPress={()=>void run(()=>open(selected,cursor))}/>}</View>}</>}
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 </View></ScrollView></SafeAreaView>;
}
