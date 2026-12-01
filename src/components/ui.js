import React from 'react';
import { Pressable, Text, TextInput, View, StyleSheet } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { colors } from '../theme';

export function Brand({ compact = false }) {
  return <View style={styles.brand}><View style={styles.brandMark}><Ionicons name="home-outline" size={compact ? 19 : 22} color={colors.white} /></View><Text style={[styles.brandText, compact && styles.brandTextCompact]}>School<Text style={styles.brandAccent}>Pay</Text></Text></View>;
}
export function AppCard({ children, style }) { return <View style={[styles.card, style]}>{children}</View>; }
export function PrimaryButton({ title, onPress, icon, disabled = false, style }) {
  return <Pressable onPress={onPress} disabled={disabled} style={({ pressed }) => [styles.primaryButton, style, disabled && styles.disabled, pressed && !disabled && styles.pressed]}><Text style={styles.primaryText}>{title}</Text>{icon ? <Ionicons name={icon} size={19} color={colors.white} style={styles.buttonIcon} /> : null}</Pressable>;
}
export function OutlineButton({ title, onPress, icon }) {
  return <Pressable onPress={onPress} style={({ pressed }) => [styles.outlineButton, pressed && styles.pressed]}>{icon ? <Ionicons name={icon} size={18} color={colors.blue} /> : null}<Text style={styles.outlineText}>{title}</Text></Pressable>;
}
export function Field({ label, value, onChangeText, placeholder, secureTextEntry, keyboardType, autoCapitalize = 'none', rightIcon, onRightPress }) {
  return <View style={styles.fieldWrap}><Text style={styles.fieldLabel}>{label}</Text><View style={styles.inputShell}><TextInput style={styles.input} value={value} onChangeText={onChangeText} placeholder={placeholder} placeholderTextColor={colors.faint} secureTextEntry={secureTextEntry} keyboardType={keyboardType} autoCapitalize={autoCapitalize} autoCorrect={false} />{rightIcon ? <Pressable onPress={onRightPress} hitSlop={10}><Ionicons name={rightIcon} size={19} color={colors.muted} /></Pressable> : null}</View></View>;
}
export function Avatar({ initials = 'ME', size = 48 }) { return <View style={[styles.avatar, { width: size, height: size, borderRadius: size / 2 }]}><Text style={styles.avatarText}>{initials}</Text></View>; }
export function SectionTitle({ title, action, onAction }) { return <View style={styles.sectionTitle}><Text style={styles.sectionHeading}>{title}</Text>{action ? <Pressable onPress={onAction}><Text style={styles.link}>{action}</Text></Pressable> : null}</View>; }
export function StatusPill({ label, pending = false }) { return <View style={[styles.statusPill, pending && styles.pendingPill]}><Text style={[styles.statusText, pending && styles.pendingText]}>{label}</Text></View>; }

const styles = StyleSheet.create({
  brand: { flexDirection: 'row', alignItems: 'center', gap: 10 }, brandMark: { width: 40, height: 40, borderRadius: 12, backgroundColor: colors.blue, alignItems: 'center', justifyContent: 'center' },
  brandText: { fontSize: 22, fontWeight: '700', letterSpacing: -0.5, color: colors.navy }, brandTextCompact: { fontSize: 19 }, brandAccent: { color: colors.blue },
  card: { borderWidth: 1, borderColor: colors.border, borderRadius: 16, backgroundColor: colors.white, padding: 16 },
  primaryButton: { minHeight: 52, borderRadius: 12, backgroundColor: colors.blue, alignItems: 'center', justifyContent: 'center', flexDirection: 'row', paddingHorizontal: 18 }, primaryText: { color: colors.white, fontSize: 15, fontWeight: '700' }, buttonIcon: { marginLeft: 8 }, disabled: { opacity: 0.45 }, pressed: { opacity: 0.78 },
  outlineButton: { minHeight: 50, borderWidth: 1, borderColor: colors.border, borderRadius: 12, backgroundColor: colors.white, alignItems: 'center', justifyContent: 'center', flexDirection: 'row', gap: 8 }, outlineText: { color: colors.blue, fontSize: 14, fontWeight: '700' },
  fieldWrap: { gap: 8, marginBottom: 16 }, fieldLabel: { color: '#34445F', fontSize: 12, fontWeight: '600' }, inputShell: { height: 48, paddingHorizontal: 14, borderWidth: 1, borderColor: '#CBD7E8', borderRadius: 11, alignItems: 'center', flexDirection: 'row', backgroundColor: colors.white }, input: { flex: 1, color: colors.text, fontSize: 14, paddingVertical: 0 },
  avatar: { backgroundColor: colors.blueTint, alignItems: 'center', justifyContent: 'center' }, avatarText: { color: colors.blue, fontSize: 14, fontWeight: '700' }, sectionTitle: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', marginBottom: 14 }, sectionHeading: { color: colors.navy, fontSize: 16, fontWeight: '600' }, link: { color: colors.blue, fontSize: 12, fontWeight: '600' },
  statusPill: { backgroundColor: colors.greenTint, paddingHorizontal: 10, paddingVertical: 5, borderRadius: 20, alignSelf: 'flex-start' }, statusText: { color: colors.green, fontSize: 10, fontWeight: '700' }, pendingPill: { backgroundColor: '#FFF5DF' }, pendingText: { color: '#A76A00' },
});
