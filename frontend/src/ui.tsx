import React, {type ReactNode} from 'react';
import {Text,TextInput,Pressable,View,useColorScheme,StyleSheet,type TextInputProps} from 'react-native';

export function useTheme(){
  const dark=useColorScheme()==='dark';
  return dark?{bg:'#101217',card:'#1b1e26',ink:'#f5f6fa',muted:'#a9b0bf',line:'#383d49',accent:'#b6f36c',onAccent:'#17220d',danger:'#ffb4ab'}:{bg:'#f7f8f4',card:'#ffffff',ink:'#181d16',muted:'#586153',line:'#dbe0d6',accent:'#243f19',onAccent:'#ffffff',danger:'#a52b26'};
}
export function Label({children}:{children:ReactNode}){const t=useTheme();return <Text style={{color:t.muted,fontSize:13,fontWeight:'600',marginBottom:5}}>{children}</Text>;}
export function Field({label,...props}:TextInputProps & {label:string}){
 const t=useTheme();return <View><Label>{label}</Label><TextInput {...props} accessibilityLabel={label} placeholderTextColor={t.muted} style={[styles.field,{color:t.ink,backgroundColor:t.card,borderColor:t.line},props.multiline&&{minHeight:96,textAlignVertical:'top'}]}/></View>;
}
export function Button({title,onPress,secondary=false,disabled=false}:{title:string;onPress:()=>void;secondary?:boolean;disabled?:boolean}){
 const t=useTheme();return <Pressable accessibilityRole="button" onPress={onPress} disabled={disabled} style={({pressed})=>[styles.button,{backgroundColor:secondary?t.card:t.accent,borderColor:secondary?t.line:t.accent,opacity:disabled?0.5:pressed?0.8:1}]}><Text style={{color:secondary?t.ink:t.onAccent,fontWeight:'700',fontSize:15,textAlign:'center'}}>{title}</Text></Pressable>;
}
export const styles=StyleSheet.create({field:{borderWidth:1,borderRadius:12,paddingHorizontal:14,paddingVertical:12,fontSize:16,minHeight:48},button:{borderWidth:1,borderRadius:12,minHeight:48,justifyContent:'center',padding:12},stack:{gap:14},card:{padding:20,borderWidth:1,borderRadius:20,gap:12},sectionTitle:{fontSize:22,fontWeight:'700',letterSpacing:-0.6}});
