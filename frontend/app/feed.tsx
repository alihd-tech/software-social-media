import React,{useEffect,useRef,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useRouter} from 'expo-router';
import {api,type FeedPost,type FeedMode,type SocialIdentity} from '../src/api';
import {useSession} from '../src/session';
import {Button,Field,styles,useTheme} from '../src/ui';

export default function Feed(){
 const t=useTheme(),s=useSession(),router=useRouter();
 const active=s.me?.identities.find(i=>i.id===s.me?.activeIdentityId);
 const [mode,setMode]=useState<FeedMode>('global'),[posts,setPosts]=useState<FeedPost[]>([]),[cursor,setCursor]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('');
 const [text,setText]=useState(''),[visibility,setVisibility]=useState<'public'|'followers'>('public'),[thread,setThread]=useState<FeedPost|null>(null),[reply,setReply]=useState(''),[replies,setReplies]=useState<FeedPost[]>([]),[replyCursor,setReplyCursor]=useState('');
 const [query,setQuery]=useState(''),[people,setPeople]=useState<SocialIdentity[]>([]);
 const sequence=useRef(0);
 const canAct=!!active&&active.role!=='viewer';
 async function load(after='',kind=mode){
  if(!s.token)return;const seq=++sequence.current;setBusy(true);setError('');
  try{const page=await api.feed(s.token,kind,after);if(seq!==sequence.current)return;setPosts(old=>after?[...old,...page.items.filter(x=>!old.some(y=>y.id===x.id))]:page.items);setCursor(page.nextCursor);}
  catch(e){if(seq===sequence.current)setError(e instanceof Error?e.message:'Unable to load feed');}finally{if(seq===sequence.current)setBusy(false);}
 }
 useEffect(()=>{setPosts([]);setCursor('');setThread(null);setPeople([]);setNotice('');setText('');setReply('');void load('',mode);return()=>{sequence.current++;};},[s.token,s.me?.activeIdentityId,mode]);
 async function run(fn:()=>Promise<void>,refresh=true){
  setBusy(true);setError('');setNotice('');
  try{await fn();if(refresh)await load();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}
 }
 async function openThread(p:FeedPost,after=''){
  if(!s.token)return;const page=await api.replies(s.token,p.id,after);setThread(p);setReplies(old=>after?[...old,...page.items.filter(x=>!old.some(y=>y.id===x.id))]:page.items);setReplyCursor(page.nextCursor);
 }
 function card(p:FeedPost,isReply=false){
  const original=!p.replyTo&&!p.repostOf;
  return <View key={p.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}>
   <Text style={{color:t.muted,fontSize:12,fontWeight:'700'}}>{p.kind.toUpperCase()} · {p.visibility==='followers'?'FOLLOWERS':'PUBLIC'}</Text>
   <Text style={{color:t.ink,fontSize:18,fontWeight:'700'}}>{p.displayName}</Text><Text style={{color:t.muted}}>@{p.handle} · {new Date(p.createdAt).toLocaleString()}</Text>
   {p.repostOf?<Text style={{color:t.muted}}>Reposted an original public post.</Text>:null}
   <Text style={{color:t.ink,fontSize:16,lineHeight:23}}>{p.body}</Text>
   {p.mentions.length>0&&<Text style={{color:t.muted}}>{p.mentions.map(h=>'@'+h).join(' · ')}</Text>}
   <Text style={{color:t.muted}}>{p.reactionCount} reactions · {p.replyCount} replies</Text>
   {canAct&&<View style={{flexDirection:'row',flexWrap:'wrap',gap:8}}>{(['like','love','insightful'] as const).map(k=><Button key={k} title={p.reaction===k?'✓ '+k:k} secondary={p.reaction!==k} disabled={busy} onPress={()=>void run(async()=>{await api.react(s.token!,p.id,p.reaction===k?'':k);if(isReply&&thread)await openThread(thread);})}/>)}</View>}
   <View style={{gap:8}}>
   <Button title={p.bookmarked?'Remove bookmark':'Bookmark'} secondary disabled={busy} onPress={()=>void run(async()=>{await api.bookmark(s.token!,p.id,!p.bookmarked);if(isReply&&thread)await openThread(thread);})}/>
   {canAct&&p.authorId!==active?.id&&<Button title={p.following?'Unfollow author':'Follow author'} secondary disabled={busy} onPress={()=>void run(async()=>{await api.follow(s.token!,p.authorId,!p.following);if(isReply&&thread)await openThread(thread);})}/>}
   {original&&<Button title="Open replies" secondary disabled={busy} onPress={()=>void run(()=>openThread(p),false)}/>}
   {canAct&&original&&p.visibility==='public'&&<Button title="Repost" secondary disabled={busy} onPress={()=>void run(async()=>{await api.createPost(s.token!,{body:'',visibility:'public',repostOf:p.id});setNotice('Reposted.');})}/>}
   {canAct&&p.authorId===active?.id&&<Button title="Delete post" secondary disabled={busy} onPress={()=>void run(async()=>{await api.deletePost(s.token!,p.id);if(thread?.id===p.id)setThread(null);else if(isReply&&thread)await openThread(thread);})}/>}
   <Button title="Report spam" secondary disabled={busy} onPress={()=>void run(async()=>{await api.report(s.token!,p.id,'spam');setNotice('Report submitted.');},false)}/>
   </View>
  </View>;
 }
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:760,alignSelf:'center',gap:16}}>
 <Button title="Workspace" secondary disabled={busy} onPress={()=>router.replace('/')}/><Text style={{color:t.muted,fontWeight:'700',letterSpacing:1.5}}>SOFTWARE / SOCIAL</Text><Text style={{color:t.ink,fontSize:36,fontWeight:'800'}}>The activity feed</Text>
 {!s.token||!active?<Text style={{color:t.muted}}>Sign in to participate in the social network.</Text>:<>
 <Text style={{color:t.muted}}>Acting as @{active.handle} · {active.kind}. Switch identities from the workspace.</Text>
 {canAct&&<View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Field label="Share an update" value={text} onChangeText={setText} multiline maxLength={2000} editable={!busy}/><View style={{flexDirection:'row',gap:8,flexWrap:'wrap'}}><Button title="Public" secondary={visibility!=='public'} disabled={busy} onPress={()=>setVisibility('public')}/><Button title="Followers" secondary={visibility!=='followers'} disabled={busy} onPress={()=>setVisibility('followers')}/></View><Text style={{color:t.muted,fontSize:12}}>Following is open; followers-only posts are not private messages.</Text><Button title="Publish" disabled={busy||!text.trim()} onPress={()=>void run(async()=>{await api.createPost(s.token!,{body:text,visibility});setText('');})}/></View>}
 <View style={{flexDirection:'row',gap:8,flexWrap:'wrap'}}>{(['global','following','bookmarks'] as const).map(v=><Button key={v} title={v==='global'?'Latest':v==='following'?'Following':'Saved'} secondary={mode!==v} disabled={busy} onPress={()=>setMode(v)}/>)}</View>
 <View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Field label="Find identities" value={query} onChangeText={setQuery} maxLength={100}/><Button title="Search people and products" secondary disabled={busy} onPress={()=>void run(async()=>{setPeople(await api.socialIdentities(s.token!,query));},false)}/>
 {people.map(i=><View key={i.id} style={{gap:6}}><Text style={{color:t.ink,fontWeight:'600'}}>{i.displayName} · @{i.handle}</Text><Text style={{color:t.muted}}>{i.kind}</Text>{canAct&&i.id!==active.id&&<Button title={i.following?'Unfollow':'Follow'} secondary disabled={busy} onPress={()=>void run(async()=>{await api.follow(s.token!,i.id,!i.following);setPeople(await api.socialIdentities(s.token!,query));})}/>}</View>)}</View>
 {!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}{!!notice&&<Text accessibilityLiveRegion="polite" style={{color:t.ink}}>{notice}</Text>}
 {thread&&<View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>Replies to @{thread.handle}</Text><Button title="Close replies" secondary disabled={busy} onPress={()=>{setThread(null);setReply('');}}/>{canAct&&<><Field label="Write a reply" value={reply} onChangeText={setReply} multiline maxLength={2000}/><Button title="Send reply" disabled={busy||!reply.trim()} onPress={()=>void run(async()=>{await api.createPost(s.token!,{body:reply,visibility:'public',replyTo:thread.id});setReply('');await openThread(thread);})}/></>}{replies.map(p=>card(p,true))}{replyCursor&&<Button title="More replies" disabled={busy} onPress={()=>void run(()=>openThread(thread,replyCursor),false)}/>}</View>}
 {posts.map(p=>card(p))}{!busy&&!posts.length&&<Text style={{color:t.muted}}>Nothing to show yet. Follow identities or publish an update.</Text>}
 <Button title="Refresh feed" secondary disabled={busy} onPress={()=>void load()}/>{!!cursor&&<Button title="Load more" disabled={busy} onPress={()=>void load(cursor)}/>}
 </>}
 </View></ScrollView></SafeAreaView>;
}
