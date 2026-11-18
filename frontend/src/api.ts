import { Platform } from 'react-native';

export type IdentityKind = 'user' | 'software' | 'organization';
export type Role = 'owner' | 'admin' | 'editor' | 'viewer';
export type Profile = { id: string; kind: IdentityKind; handle: string; displayName: string; bio: string; role: Role };
export type Session = { token: string; activeIdentityId: string };
export type Me = { activeIdentityId: string; identities: Profile[] };
export type SoftwareDetails = {tagline:string;description:string;category:string;license:string;websiteUrl:string;repositoryUrl:string;documentationUrl:string;logoUrl:string;coverUrl:string;screenshots:string[];technologies:string[];platforms:string[];published:boolean};
export type SoftwareProduct = SoftwareDetails & {id:string;handle:string;displayName:string;bio:string};
export type FeedMode='global'|'following'|'bookmarks';
export type FeedPost={id:string;authorId:string;handle:string;displayName:string;kind:IdentityKind;body:string;visibility:'public'|'followers';replyTo:string;repostOf:string;createdAt:string;reaction:string;reactionCount:number;replyCount:number;bookmarked:boolean;following:boolean;mentions:string[]};
export type SocialIdentity={id:string;kind:IdentityKind;handle:string;displayName:string;bio:string;following:boolean};
export type FeedPage={items:FeedPost[];nextCursor:string};
export type DiscoveryItem={id:string;handle:string;displayName:string;tagline:string;category:string;license:string;technologies:string[];platforms:string[];followers:number;trendingScore:number};
export type Category={name:string;count:number};
export type Collection={id:string;name:string;createdAt:string;count:number};
const params=(v:Record<string,string>)=>Object.entries(v).map(([k,x])=>encodeURIComponent(k)+'='+encodeURIComponent(x)).join('&');
export type Release={id:string;version:string;title:string;notes:string;source:'manual'|'github';url:string;prerelease:boolean;releasedAt:string;announced:boolean};
export type GithubConnection={repository:string;lastSyncAt:string|null;verified:boolean};
export type Community={id:string;softwareId:string;handle:string;title:string;description:string;joined:boolean;members:number};
export type Topic={id:string;authorId:string;handle:string;kind:'discussion'|'question'|'feature'|'bug';title:string;body:string;createdAt:string;closed:boolean;replyCount:number};
export type CommunityReply={id:string;authorId:string;handle:string;body:string;createdAt:string};
export type Conversation={id:string;peerId:string;handle:string;displayName:string;blocked:boolean;blockedByMe:boolean;createdAt:string};
export type DirectMessage={id:string;senderId:string;body:string;createdAt:string};
export type IdentityNotification={id:string;kind:string;actorHandle:string;subjectId:string;createdAt:string;read:boolean};
export type Page<T>={items:T[];nextCursor:string};
export type Reputation={average:number;reviewCount:number;endorsements:number;distribution:number[]};
export type Review={id:string;handle:string;displayName:string;rating:number;body:string;createdAt:string;updatedAt:string;helpful:number};
export type MyReview={eligible:boolean;rating:number;body:string;endorsed:boolean};
export type RelatedProduct={id:string;handle:string;displayName:string;tagline:string;category:string;kind:string;reason:string};
export type Recommendation={id:string;handle:string;displayName:string;tagline:string;category:string;rating:number;reviewCount:number;score:number;reason:string};
export type SessionInfo={id:string;createdAt:string;expiresAt:string;current:boolean};
export type ReportCase={id:string;kind:'post'|'review';body:string;reports:number;firstReportedAt:string};
export class ApiError extends Error {
  constructor(readonly status: number, message: string) { super(message); }
}
const base = (process.env.EXPO_PUBLIC_API_URL || (Platform.OS === 'android' ? 'http://10.0.2.2:8080' : 'http://localhost:8080')).replace(/\/$/, '');
async function request<T>(path: string, method = 'GET', token?: string, body?: unknown): Promise<T> {
  const headers: Record<string,string> = { Accept: 'application/json' };
  if (token) headers.Authorization = 'Bearer ' + token;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const controller=new AbortController();
  const timer=setTimeout(()=>controller.abort(),20000);
  let res:Response;
  try{res=await fetch(base+'/v1'+path,{method,headers,body:body===undefined?undefined:JSON.stringify(body),signal:controller.signal});}
  catch(e){if(controller.signal.aborted)throw new Error('Request timed out. Refresh before retrying a write.');throw e;}
  finally{clearTimeout(timer);}
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw new ApiError(res.status, typeof data.error === 'string' ? data.error : 'Request failed (' + res.status + ')');
  }
  return (res.status === 204 ? undefined : await res.json()) as T;
}
const managed=(id:string)=>'/managed/software/'+encodeURIComponent(id);
const community=(id:string)=>'/communities/'+encodeURIComponent(id);
const topicPath=(id:string,topic:string)=>community(id)+'/topics/'+encodeURIComponent(topic);
const conversation=(id:string)=>'/messages/conversations/'+encodeURIComponent(id);
export const api = {
 sessions:(token:string)=>request<SessionInfo[]>('/auth/sessions','GET',token),
 revokeOthers:(token:string)=>request<void>('/auth/sessions/revoke-others','POST',token),
 changePassword:(token:string,currentPassword:string,newPassword:string)=>request<void>('/auth/password','POST',token,{currentPassword,newPassword}),
 moderationAccess:(token:string)=>request<{allowed:boolean}>('/moderation/access','GET',token),
 moderationReports:(token:string)=>request<ReportCase[]>('/moderation/reports','GET',token),
 resolveReport:(token:string,kind:'post'|'review',id:string,action:'dismiss'|'hide',reason:string)=>request<void>('/moderation/'+kind+'/'+encodeURIComponent(id)+'/resolve','POST',token,{action,reason}),
 reputation:(handle:string)=>request<Reputation>('/software/'+encodeURIComponent(handle)+'/reputation'),
 reviews:(handle:string,after='')=>request<Page<Review>>('/software/'+encodeURIComponent(handle)+'/reviews?'+params({after})),
 myReview:(token:string,id:string)=>request<MyReview>('/reputation/software/'+encodeURIComponent(id)+'/mine','GET',token),
 saveReview:(token:string,id:string,rating:number,body:string)=>request<void>('/reputation/software/'+encodeURIComponent(id)+'/review','PUT',token,{rating,body}),
 deleteReview:(token:string,id:string)=>request<void>('/reputation/software/'+encodeURIComponent(id)+'/review','DELETE',token),
 endorse:(token:string,id:string,endorsed:boolean)=>request<void>('/reputation/software/'+encodeURIComponent(id)+'/endorsement','PUT',token,{endorsed}),
 helpful:(token:string,id:string,helpful:boolean)=>request<void>('/reputation/reviews/'+encodeURIComponent(id)+'/helpful','PUT',token,{helpful}),
 reportReview:(token:string,id:string,reason:string)=>request<void>('/reputation/reviews/'+encodeURIComponent(id)+'/report','POST',token,{reason}),
 relationships:(handle:string)=>request<RelatedProduct[]>('/software/'+encodeURIComponent(handle)+'/relationships'),
 managedRelationships:(token:string,id:string)=>request<RelatedProduct[]>(managed(id)+'/relationships','GET',token),
 setRelationship:(token:string,id:string,target:string,kind:'alternative'|'integration'|'related',saved:boolean)=>request<void>(managed(id)+'/relationships/'+encodeURIComponent(target),'PUT',token,{kind,saved}),
 recommendations:(token:string)=>request<Recommendation[]>('/discovery/recommendations','GET',token),
 publicReleases:(handle:string)=>request<Release[]>('/software/'+encodeURIComponent(handle)+'/releases'),
 managedReleases:(token:string,id:string)=>request<Release[]>(managed(id)+'/releases','GET',token),
 createRelease:(token:string,id:string,body:{version:string;title:string;notes:string;prerelease:boolean})=>request<void>(managed(id)+'/releases','POST',token,body),
 announceRelease:(token:string,id:string,release:string)=>request<void>(managed(id)+'/releases/'+encodeURIComponent(release)+'/announce','POST',token),
 githubConnection:(token:string,id:string)=>request<GithubConnection>(managed(id)+'/github','GET',token),
 connectGithub:(token:string,id:string,repository:string)=>request<void>(managed(id)+'/github','PUT',token,{repository}),
 disconnectGithub:(token:string,id:string)=>request<void>(managed(id)+'/github','DELETE',token),
 syncGithub:(token:string,id:string)=>request<{processed:number}>(managed(id)+'/github/sync','POST',token),
 communities:(token:string,q='')=>request<Community[]>('/communities?'+params({q}),'GET',token),
 saveCommunity:(token:string,id:string,title:string,description:string)=>request<void>(managed(id)+'/community','PUT',token,{title,description}),
 joinCommunity:(token:string,id:string,joined:boolean)=>request<void>(community(id)+'/membership','PUT',token,{joined}),
 topics:(token:string,id:string,after='')=>request<Page<Topic>>(community(id)+'/topics?'+params({after}),'GET',token),
 createTopic:(token:string,id:string,body:{kind:Topic['kind'];title:string;body:string})=>request<void>(community(id)+'/topics','POST',token,body),
 topicReplies:(token:string,id:string,topic:string,after='')=>request<Page<CommunityReply>>(topicPath(id,topic)+'/replies?'+params({after}),'GET',token),
 createTopicReply:(token:string,id:string,topic:string,body:string)=>request<void>(topicPath(id,topic)+'/replies','POST',token,{body}),
 topicState:(token:string,id:string,topic:string,body:{closed?:boolean;deleted?:boolean})=>request<void>(topicPath(id,topic)+'/state','PUT',token,body),
 conversations:(token:string)=>request<Conversation[]>('/messages/conversations','GET',token),
 startConversation:(token:string,peerId:string)=>request<void>('/messages/conversations','POST',token,{peerId}),
 messages:(token:string,id:string,after='')=>request<Page<DirectMessage>>(conversation(id)+'?'+params({after}),'GET',token),
 sendMessage:(token:string,id:string,body:string)=>request<void>(conversation(id),'POST',token,{body}),
 messageBlock:(token:string,id:string,blocked:boolean)=>request<void>('/messages/blocks/'+encodeURIComponent(id),'PUT',token,{blocked}),
 notifications:(token:string,after='')=>request<Page<IdentityNotification>>('/notifications?'+params({after}),'GET',token),
 markNotification:(token:string,id:string)=>request<void>('/notifications/'+encodeURIComponent(id)+'/read','PUT',token),
 markAllNotifications:(token:string)=>request<void>('/notifications/read-all','POST',token),
  feed:(token:string,mode:FeedMode,after='')=>request<FeedPage>('/social/feed?'+params({mode,after}),'GET',token),
  socialIdentities:(token:string,q:string)=>request<SocialIdentity[]>('/social/identities?'+params({q}),'GET',token),
  follow:(token:string,id:string,following:boolean)=>request<void>('/social/follows/'+encodeURIComponent(id),'PUT',token,{following}),
  createPost:(token:string,body:{body:string;visibility:'public'|'followers';replyTo?:string;repostOf?:string})=>request<void>('/social/posts','POST',token,body),
  replies:(token:string,id:string,after='')=>request<FeedPage>('/social/posts/'+encodeURIComponent(id)+'/replies?'+params({after}),'GET',token),
  deletePost:(token:string,id:string)=>request<void>('/social/posts/'+encodeURIComponent(id),'DELETE',token),
  react:(token:string,id:string,kind:string)=>request<void>('/social/posts/'+encodeURIComponent(id)+'/reaction','PUT',token,{kind}),
  bookmark:(token:string,id:string,saved:boolean)=>request<void>('/social/posts/'+encodeURIComponent(id)+'/bookmark','PUT',token,{saved}),
  report:(token:string,id:string,reason:'spam'|'abuse'|'other')=>request<void>('/social/posts/'+encodeURIComponent(id)+'/reports','POST',token,{reason}),
  discover:(filters:{q:string;category:string;technology:string;platform:string;sort:string})=>request<DiscoveryItem[]>('/discovery/software?'+params(filters)),
  categories:()=>request<Category[]>('/discovery/categories'),
  collections:(token:string)=>request<Collection[]>('/collections','GET',token),
  createCollection:(token:string,name:string)=>request<void>('/collections','POST',token,{name}),
  deleteCollection:(token:string,id:string)=>request<void>('/collections/'+encodeURIComponent(id),'DELETE',token),
  collectionItems:(token:string,id:string)=>request<DiscoveryItem[]>('/collections/'+encodeURIComponent(id)+'/items','GET',token),
  saveCollectionItem:(token:string,id:string,product:string,saved:boolean)=>request<void>('/collections/'+encodeURIComponent(id)+'/items/'+encodeURIComponent(product),'PUT',token,{saved}),
  directory: (after = '') => request<{items:SoftwareProduct[];nextCursor:string}>('/software?limit=20'+(after?'&after='+encodeURIComponent(after):'')),
  publicSoftware: (handle:string) => request<SoftwareProduct>('/software/'+encodeURIComponent(handle)),
  managedSoftware: (token:string,id:string) => request<SoftwareProduct>('/managed/software/'+encodeURIComponent(id),'GET',token),
  saveSoftware: (token:string,id:string,details:SoftwareDetails) => request<SoftwareProduct>('/managed/software/'+encodeURIComponent(id),'PUT',token,details),
  register: (body: {email:string; password:string; handle:string; displayName:string}) => request<Session>('/auth/register','POST',undefined,body),
  login: (body: {email:string; password:string}) => request<Session>('/auth/login','POST',undefined,body),
  logout: (token:string) => request<void>('/auth/logout','POST',token),
  me: (token:string) => request<Me>('/me','GET',token),
  create: (token:string, body:{kind:Exclude<IdentityKind,'user'>;handle:string;displayName:string;bio:string}) => request<Profile>('/identities','POST',token,body),
  edit: (token:string,id:string,body:{displayName:string;bio:string}) => request<Profile>('/identities/'+encodeURIComponent(id),'PATCH',token,body),
  activate: (token:string,id:string) => request<{activeIdentityId:string}>('/identities/'+encodeURIComponent(id)+'/activate','POST',token),
};
