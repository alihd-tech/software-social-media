import React,{useEffect,useState} from 'react';
import {ScrollView,Text,View} from 'react-native';
import {SafeAreaView} from 'react-native-safe-area-context';
import {useLocalSearchParams,useRouter} from 'expo-router';
import {api,type Reputation,type Review,type RelatedProduct,type SoftwareProduct,type MyReview} from '../../src/api';
import {useSession} from '../../src/session';
import {Button,Field,styles,useTheme} from '../../src/ui';

export default function ProductReputation(){
 const t=useTheme(),router=useRouter(),s=useSession(),{handle}=useLocalSearchParams<{handle:string}>();
 const [product,setProduct]=useState<SoftwareProduct|null>(null),[summary,setSummary]=useState<Reputation|null>(null),[reviews,setReviews]=useState<Review[]>([]),[related,setRelated]=useState<RelatedProduct[]>([]),[mine,setMine]=useState<MyReview|null>(null),[cursor,setCursor]=useState(''),[rating,setRating]=useState(0),[body,setBody]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('');
 async function refresh(resetForm=false){
  if(!handle)return;
  const [p,v,page,links]=await Promise.all([api.publicSoftware(handle),api.reputation(handle),api.reviews(handle),api.relationships(handle)]);
  const own=s.token?await api.myReview(s.token,p.id):null;
  setProduct(p);setSummary(v);setReviews(page.items);setCursor(page.nextCursor);setRelated(links);setMine(own);
  if(resetForm){setRating(own?.rating||0);setBody(own?.body||'');}
 }
 useEffect(()=>{let live=true;setProduct(null);setSummary(null);setReviews([]);setRelated([]);setMine(null);setRating(0);setBody('');setCursor('');setError('');setNotice('');setBusy(false);
  if(!handle)return;setBusy(true);
  (async()=>{try{const [p,v,page,links]=await Promise.all([api.publicSoftware(handle),api.reputation(handle),api.reviews(handle),api.relationships(handle)]);const own=s.token?await api.myReview(s.token,p.id):null;if(!live)return;setProduct(p);setSummary(v);setReviews(page.items);setCursor(page.nextCursor);setRelated(links);setMine(own);setRating(own?.rating||0);setBody(own?.body||'');}catch(e){if(live)setError(e instanceof Error?e.message:'Unable to load');}finally{if(live)setBusy(false);}})();
  return()=>{live=false;};
 },[handle,s.token]);
 async function run(fn:()=>Promise<void>){setBusy(true);setError('');setNotice('');try{await fn();}catch(e){setError(e instanceof Error?e.message:'Request failed');}finally{setBusy(false);}}
 const personal=s.me?.identities.find(v=>v.kind==='user');
 return <SafeAreaView style={{flex:1,backgroundColor:t.bg}}><ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{padding:20}}><View style={{width:'100%',maxWidth:760,alignSelf:'center',gap:16}}>
 <Button title="Product profile" secondary disabled={busy} onPress={()=>router.replace({pathname:'/software/[handle]',params:{handle}})}/>
 <Text style={{color:t.muted,fontSize:12,fontWeight:'700',letterSpacing:1.5}}>SOFTWARE / REPUTATION</Text><Text style={{color:t.ink,fontSize:34,fontWeight:'800'}}>{product?.displayName||'Product reviews'}</Text>
 <Button title="Refresh" secondary disabled={busy} onPress={()=>void run(()=>refresh(true))}/>
 {summary&&<View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.ink,fontSize:44,fontWeight:'800'}}>{summary.reviewCount?summary.average.toFixed(1)+' / 5':'Not rated'}</Text><Text style={{color:t.muted}}>{summary.reviewCount} reviews · {summary.endorsements} endorsements</Text>
 {[5,4,3,2,1].map(n=><View key={n} style={{flexDirection:'row',alignItems:'center',gap:10}}><Text style={{width:35,color:t.ink}}>{n} ★</Text><View style={{flex:1,height:8,borderRadius:4,backgroundColor:t.line,overflow:'hidden'}}><View style={{height:8,backgroundColor:t.accent,width:(100*summary.distribution[n-1]/Math.max(1,summary.reviewCount))+'%' as `${number}%`}}/></View><Text style={{color:t.muted,minWidth:24,textAlign:'right'}}>{summary.distribution[n-1]}</Text></View>)}
 <Text style={{color:t.muted,fontSize:12}}>Community opinions, not verified usage or ownership assessments.</Text></View>}
 {product&&s.token&&mine&&<View style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={[styles.sectionTitle,{color:t.ink}]}>Your contribution</Text><Text style={{color:t.muted}}>Reviews and endorsements belong to your personal account, not the selected social identity. Your review is publicly attributed to @{personal?.handle||'your personal profile'}.</Text>
 {mine.eligible?<><View style={{flexDirection:'row',gap:6,flexWrap:'wrap'}}>{[1,2,3,4,5].map(n=><Button key={n} title={n+' ★'} secondary={rating!==n} disabled={busy} onPress={()=>setRating(n)}/>)}</View><Field label="Share your experience" value={body} onChangeText={setBody} maxLength={2000} multiline editable={!busy}/><Button title={mine.rating?'Update review':'Publish review'} disabled={busy||rating<1||!body.trim()} onPress={()=>void run(async()=>{await api.saveReview(s.token!,product.id,rating,body);await refresh(true);setNotice('Review saved.');})}/><Button title={mine.endorsed?'Remove endorsement':'Endorse software'} secondary disabled={busy} onPress={()=>void run(async()=>{await api.endorse(s.token!,product.id,!mine.endorsed);await refresh();})}/></>:<Text style={{color:t.muted}}>Product members cannot review or endorse their own software.</Text>}
 {mine.rating>0&&<Button title="Delete my review" secondary disabled={busy} onPress={()=>void run(async()=>{await api.deleteReview(s.token!,product.id);await refresh(true);})}/>}
 {!mine.eligible&&mine.endorsed&&<Button title="Remove my endorsement" secondary disabled={busy} onPress={()=>void run(async()=>{await api.endorse(s.token!,product.id,false);await refresh();})}/>}
 </View>}
 {!s.token&&<Text style={{color:t.muted}}>Sign in to write a review, endorse or vote.</Text>}
 <Text style={[styles.sectionTitle,{color:t.ink}]}>Reviews</Text>{reviews.map(r=><View key={r.id} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.ink,fontWeight:'700'}}>{r.displayName} · {r.rating} / 5</Text><Text style={{color:t.muted}}>@{r.handle} · {new Date(r.updatedAt).toLocaleDateString()}</Text><Text style={{color:t.ink,lineHeight:23}}>{r.body}</Text><Text style={{color:t.muted}}>{r.helpful} helpful votes</Text>
 {s.token&&mine?.eligible&&r.handle!==personal?.handle&&<View style={{flexDirection:'row',gap:8,flexWrap:'wrap'}}><Button title="Helpful" secondary disabled={busy} onPress={()=>void run(async()=>{await api.helpful(s.token!,r.id,true);await refresh();})}/><Button title="Undo vote" secondary disabled={busy} onPress={()=>void run(async()=>{await api.helpful(s.token!,r.id,false);await refresh();})}/></View>}
 {s.token&&<Button title="Report review" secondary disabled={busy} onPress={()=>void run(async()=>{await api.reportReview(s.token!,r.id,'other');setNotice('Report recorded.');})}/>}</View>)}
 {!busy&&!reviews.length&&<Text style={{color:t.muted}}>No eligible reviews yet.</Text>}{!!cursor&&<Button title="Older reviews" disabled={busy} onPress={()=>void run(async()=>{const p=await api.reviews(handle,cursor);setReviews(old=>[...old,...p.items.filter(x=>!old.some(y=>y.id===x.id))]);setCursor(p.nextCursor);})}/>}
 <Text style={[styles.sectionTitle,{color:t.ink}]}>Alternatives and related products</Text>{related.map(p=><View key={p.id+':'+p.kind} style={[styles.card,{backgroundColor:t.card,borderColor:t.line}]}><Text style={{color:t.muted,fontWeight:'700'}}>{p.kind.toUpperCase()} · {p.category}</Text><Text style={[styles.sectionTitle,{color:t.ink}]}>{p.displayName}</Text><Text style={{color:t.ink}}>{p.tagline}</Text><Text style={{color:t.muted}}>{p.reason} · Unverified relationship</Text><Button title="View software" secondary disabled={busy} onPress={()=>router.push({pathname:'/software/[handle]',params:{handle:p.handle}})}/></View>)}
 {!busy&&!related.length&&<Text style={{color:t.muted}}>No related products yet.</Text>}
 {!!notice&&<Text accessibilityLiveRegion="polite" style={{color:t.ink}}>{notice}</Text>}{!!error&&<Text accessibilityLiveRegion="polite" style={{color:t.danger}}>{error}</Text>}
 </View></ScrollView></SafeAreaView>;
}
