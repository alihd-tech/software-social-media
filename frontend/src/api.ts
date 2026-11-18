import { Platform } from 'react-native';

export type IdentityKind = 'user' | 'software' | 'organization';
export type Role = 'owner' | 'admin' | 'editor' | 'viewer';
export type Profile = { id: string; kind: IdentityKind; handle: string; displayName: string; bio: string; role: Role };
export type Session = { token: string; activeIdentityId: string };
export type Me = { activeIdentityId: string; identities: Profile[] };
export type SoftwareDetails = {tagline:string;description:string;category:string;license:string;websiteUrl:string;repositoryUrl:string;documentationUrl:string;logoUrl:string;coverUrl:string;screenshots:string[];technologies:string[];platforms:string[];published:boolean};
export type SoftwareProduct = SoftwareDetails & {id:string;handle:string;displayName:string;bio:string};
export class ApiError extends Error {
  constructor(readonly status: number, message: string) { super(message); }
}
const base = (process.env.EXPO_PUBLIC_API_URL || (Platform.OS === 'android' ? 'http://10.0.2.2:8080' : 'http://localhost:8080')).replace(/\/$/, '');
async function request<T>(path: string, method = 'GET', token?: string, body?: unknown): Promise<T> {
  const headers: Record<string,string> = { Accept: 'application/json' };
  if (token) headers.Authorization = 'Bearer ' + token;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const res = await fetch(base + '/v1' + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw new ApiError(res.status, typeof data.error === 'string' ? data.error : 'Request failed (' + res.status + ')');
  }
  return (res.status === 204 ? undefined : await res.json()) as T;
}
export const api = {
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
