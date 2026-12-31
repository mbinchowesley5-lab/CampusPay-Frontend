import React, { useEffect, useMemo, useRef, useState } from 'react';
import { ActivityIndicator, Alert, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import { Avatar, AppCard, Field, OutlineButton, PrimaryButton, SectionTitle, StatusPill } from '../components/ui';
import { account } from '../data';
import { colors, formatAmount } from '../theme';
import { initiatePayment, waitForPayment } from '../api';

function Page({ children, contentStyle }) {
  return <SafeAreaView style={styles.safePage} edges={['top']}><ScrollView style={styles.page} contentContainerStyle={[styles.pageContent, contentStyle]} showsVerticalScrollIndicator={false}>{children}</ScrollView></SafeAreaView>;
}
function PageHeading({ eyebrow, title, right }) {
  return <View style={styles.pageHeading}>{right ? <View style={styles.headingRow}><View><Text style={styles.eyebrow}>{eyebrow}</Text><Text style={styles.pageTitle}>{title}</Text></View>{right}</View> : <><Text style={styles.eyebrow}>{eyebrow}</Text><Text style={styles.pageTitle}>{title}</Text></>}</View>;
}
function StudentRow({ onPress }) {
  return <Pressable style={styles.studentRow} onPress={onPress}><View style={styles.iconTile}><Ionicons name="school-outline" size={20} color={colors.blue} /></View><View style={styles.flex}><Text style={styles.rowTitle}>{account.studentName}</Text><Text style={styles.smallMuted}>Student ID: {account.studentId}</Text></View><Ionicons name="chevron-forward" size={18} color={colors.faint} /></Pressable>;
}
function TransactionRow({ item, onPress }) {
  return <Pressable style={styles.transactionRow} onPress={onPress}><View style={styles.iconTile}><Ionicons name="school-outline" size={20} color={colors.blue} /></View><View style={styles.transactionMain}><Text style={styles.rowTitle} numberOfLines={1}>{item.name}</Text><Text style={styles.tinyMuted}>{item.date}</Text><Text style={styles.tinyMuted}>{item.method} · {item.id}</Text></View><View style={styles.transactionEnd}><Text style={styles.amountSmall}>{formatAmount(item.amount)}</Text><StatusPill label={item.status} pending={item.status === 'Pending'} /></View></Pressable>;
}

export function HomeScreen({ navigation, transactions, completedAmount }) {
  const paid = 240000 + completedAmount; const total = 400000; const outstanding = Math.max(total - paid, 0); const progress = Math.min(paid / total, 1);
  return <Page><PageHeading eyebrow="Student dashboard" title={account.studentName} right={<Avatar />} /><StudentRow onPress={() => navigation.navigate('LinkedStudents')} /><AppCard style={styles.balanceCard}><View style={styles.balanceTop}><Text style={styles.cardLabel}>Outstanding balance</Text><View style={styles.duePill}><Text style={styles.dueText}>Due 30 Apr</Text></View></View><Text style={styles.balanceAmount}>{formatAmount(outstanding)}</Text><View style={styles.progressMeta}><Text style={styles.cardLabel}>Fee payment progress</Text><Text style={styles.progressValue}>{Math.round(progress * 100)}%</Text></View><View style={styles.progressTrack}><View style={[styles.progressFill, { width: `${Math.round(progress * 100)}%` }]} /></View><View style={styles.balanceStats}><View style={styles.statCell}><Text style={styles.cardLabel}>Total fees</Text><Text style={styles.statValue}>{formatAmount(total)}</Text></View><View style={styles.statCell}><Text style={styles.cardLabel}>Amount paid</Text><Text style={styles.statValue}>{formatAmount(paid)}</Text></View></View><PrimaryButton title="Pay school fees" icon="chevron-forward" onPress={() => navigation.navigate('Payments')} /></AppCard><SectionTitle title="Recent payments" action="View all" onAction={() => navigation.navigate('History')} /><AppCard style={styles.listCard}>{transactions.slice(0, 2).map((item) => <TransactionRow key={item.id} item={item} onPress={() => navigation.navigate('TransactionDetails', { item })} />)}</AppCard><Text style={styles.homeFooter}>SchoolPay · Secure school payments</Text></Page>;
}

export function PaymentsScreen({ navigation, selectedIds, toggleFee, onContinue, fees }) {
  const selectedTotal = fees.filter((f) => selectedIds.includes(f.id)).reduce((sum, f) => sum + f.amount, 0);
  return <View style={styles.flex}><Page contentStyle={{ paddingBottom: 100 }}><View style={styles.simpleTop}><Text style={styles.centerTitle}>School fees</Text></View><AppCard style={styles.payingCard}><Avatar initials="DE" /><View style={styles.flex}><Text style={styles.cardLabel}>Paying for</Text><Text style={styles.rowTitle}>{account.studentName}</Text><Text style={styles.smallMuted}>{account.className} · {account.academicYear}</Text></View></AppCard><SectionTitle title="Outstanding fees" action={`${fees.length} ${fees.length === 1 ? 'item' : 'items'} due`} />{fees.length ? <AppCard style={styles.feeList}>{fees.map((fee, index) => { const selected = selectedIds.includes(fee.id); return <Pressable key={fee.id} style={[styles.feeRow, index < fees.length - 1 && styles.rowDivider]} onPress={() => toggleFee(fee.id)}><View style={[styles.checkbox, selected && styles.checked]}>{selected ? <Ionicons name="checkmark" size={16} color={colors.white} /> : null}</View><View style={styles.flex}><Text style={styles.rowTitle}>{fee.name}</Text><Text style={styles.tinyMuted}>{fee.detail}</Text></View><Text style={styles.amountSmall}>{formatAmount(fee.amount)}</Text></Pressable>; })}</AppCard> : <AppCard style={styles.emptyCard}><Ionicons name="checkmark-circle-outline" size={28} color={colors.green} /><Text style={styles.emptyTitle}>No outstanding fees</Text><Text style={styles.smallMuted}>All listed fees have been paid in this demo.</Text></AppCard>}{fees.length ? <View style={styles.securityNotice}><Ionicons name="shield-checkmark-outline" size={18} color="#55708F" /><Text style={styles.noticeText}>{selectedIds.length === fees.length ? 'All required fees are selected.' : `${selectedIds.length} of ${fees.length} fees selected.`} Payments are simulated in this demo.</Text></View> : null}{fees.length ? <AppCard style={styles.summaryCard}><View style={styles.summaryRow}><Text style={styles.cardLabel}>Selected fees</Text><Text style={styles.summaryValue}>{formatAmount(selectedTotal)}</Text></View><View style={styles.summaryRow}><Text style={styles.cardLabel}>Processing fee</Text><Text style={styles.freeText}>Free</Text></View><View style={styles.summaryRule} /><View style={styles.summaryRow}><Text style={styles.summaryStrong}>Total to pay</Text><Text style={styles.summaryTotal}>{formatAmount(selectedTotal)}</Text></View></AppCard> : null}</Page><View style={styles.stickyAction}><PrimaryButton title="Continue to payment" icon="chevron-forward" onPress={onContinue} disabled={!selectedTotal} /></View></View>;
}

export function HistoryScreen({ navigation, transactions }) {
  const [filter, setFilter] = useState('All'); const filtered = useMemo(() => transactions.filter((t) => filter === 'All' || t.status === filter), [transactions, filter]); const totalPaid = transactions.filter((t) => t.status === 'Successful').reduce((sum, t) => sum + t.amount, 0);
  return <Page><View style={styles.simpleTop}><Text style={styles.centerTitle}>Transaction history</Text><Pressable style={styles.downloadButton} onPress={() => Alert.alert('Demo only', 'Receipt export is not connected in this frontend.')}><Ionicons name="download-outline" size={20} color={colors.navy} /></Pressable></View><AppCard style={styles.yearCard}><View><Text style={styles.cardLabel}>Total paid this year</Text><Text style={styles.yearAmount}>{formatAmount(totalPaid)}</Text></View><View style={styles.iconTile}><Ionicons name="receipt-outline" size={22} color={colors.blue} /></View></AppCard><View style={styles.filterRow}>{['All', 'Successful', 'Pending'].map((item) => <Pressable key={item} onPress={() => setFilter(item)} style={[styles.filterChip, filter === item && styles.filterActive]}><Text style={[styles.filterText, filter === item && styles.filterTextActive]}>{item}</Text></Pressable>)}</View><View style={styles.yearHeading}><Text style={styles.smallMuted}>2025</Text><Text style={styles.smallMuted}>{filtered.length} {filtered.length === 1 ? 'transaction' : 'transactions'}</Text></View>{filtered.length ? <AppCard style={styles.historyList}>{filtered.map((item) => <TransactionRow key={item.id} item={item} onPress={() => navigation.navigate('TransactionDetails', { item })} />)}</AppCard> : <AppCard style={styles.emptyCard}><Ionicons name="receipt-outline" size={28} color={colors.faint} /><Text style={styles.emptyTitle}>No {filter.toLowerCase()} transactions</Text><Text style={styles.smallMuted}>Your payment activity will appear here.</Text></AppCard>}</Page>;
}

const profileOptions = [
  { title: 'Personal information', detail: 'Update your account details', icon: 'person-outline', route: 'PersonalInformation' },
  { title: 'Linked students', detail: 'Daniel Etoa · 1 student', icon: 'school-outline', route: 'LinkedStudents' },
  { title: 'Security & privacy', detail: 'Password and account security', icon: 'shield-checkmark-outline', route: 'SecurityPrivacy' },
  { title: 'Notifications', detail: 'Payment reminders and receipts', icon: 'notifications-outline', route: 'Notifications' },
];
export function ProfileScreen({ navigation, user, onLogout }) {
  return <Page><View style={styles.simpleTop}><Text style={styles.centerTitle}>Profile</Text></View><AppCard style={styles.profileCard}><Avatar size={64} /><Text style={styles.profileName}>{user.name}</Text><Text style={styles.profileEmail}>{user.email || 'parent@schoolpay.demo'}</Text><StatusPill label="Verified account" /></AppCard><AppCard style={styles.profileOptions}>{profileOptions.map((option, index) => <Pressable key={option.route} style={[styles.profileOption, index < profileOptions.length - 1 && styles.rowDivider]} onPress={() => navigation.navigate(option.route)}><View style={styles.iconTile}><Ionicons name={option.icon} size={20} color={colors.blue} /></View><View style={styles.flex}><Text style={styles.rowTitle}>{option.title}</Text><Text style={styles.tinyMuted}>{option.detail}</Text></View><Ionicons name="chevron-forward" size={18} color={colors.faint} /></Pressable>)}</AppCard><OutlineButton title="Log out" icon="log-out-outline" onPress={onLogout} /><Text style={styles.homeFooter}>SchoolPay · Secure school payments</Text></Page>;
}

function friendlyReason(reason = '') {
  const r = reason.toUpperCase();
  if (/REJECT|DECLIN|DENIED/.test(r)) return 'The payment request was declined on your phone.';
  if (/NOT_ENOUGH|INSUFFICIENT|FUNDS/.test(r)) return 'Your MoMo balance is too low for this payment.';
  if (/TIMEOUT|EXPIRED/.test(r)) return 'The request expired before it was approved.';
  if (/NOT_FOUND|NOT_ALLOWED/.test(r)) return 'This number cannot make MTN MoMo payments.';
  return 'The payment was not completed.';
}

export function PaymentReviewScreen({ navigation, selectedIds, onPaymentComplete, fees, user }) {
  const [method, setMethod] = useState('MTN MoMo');
  const [phone, setPhone] = useState('');
  const [phase, setPhase] = useState('idle'); // idle | starting | waiting
  const [error, setError] = useState('');
  const alive = useRef(true);
  const leaving = useRef(false);
  const startedRef = useRef(null);
  const selected = fees.filter((f) => selectedIds.includes(f.id));
  const amount = selected.reduce((sum, f) => sum + f.amount, 0);
  const methods = [
    { name: 'MTN MoMo', icon: 'phone-portrait-outline', available: true },
    { name: 'Orange Money', icon: 'wallet-outline', available: false },
    { name: 'Bank card', icon: 'card-outline', available: false },
  ];
  const busy = phase !== 'idle';

  useEffect(() => { alive.current = true; return () => { alive.current = false; }; }, []);
  // Do not let the student leave while a payment is waiting for approval.
  useEffect(() => navigation.addListener('beforeRemove', (e) => { if (busy && !leaving.current) e.preventDefault(); }), [navigation, busy]);

  const pay = async () => {
    setError('');
    if (!phone.trim()) { setError('Enter the MTN MoMo number to charge.'); return; }
    startedRef.current = null;
    setPhase('starting');
    try {
      const started = await initiatePayment({
        studentName: account.studentName, email: user?.email || '', phoneNumber: phone,
        feeIds: selected.map((f) => f.id), amountXAF: amount,
      });
      startedRef.current = started.referenceId;
      if (!alive.current) return;
      setPhase('waiting');
      const result = await waitForPayment(started.referenceId, { shouldStop: () => !alive.current });
      if (!alive.current) return;
      leaving.current = true;
      onPaymentComplete({ amount, method, fees: selected, phone, result });
    } catch (e) {
      if (!alive.current) return;
      const ref = startedRef.current;
      setError(ref ? `We lost contact with the server. Your payment may still go through. Check History before trying again. Reference: ${ref}` : (e.message || 'Payment failed. Please try again.'));
      setPhase('idle');
    }
  };

  return <Page>
    <View style={styles.simpleTop}>
      <Pressable onPress={() => navigation.goBack()} disabled={busy}><Ionicons name="arrow-back" size={22} color={busy ? colors.faint : colors.navy} /></Pressable>
      <Text style={styles.centerTitle}>Review payment</Text><View style={{ width: 22 }} />
    </View>
    <Text style={styles.detailIntro}>Confirm the fee details, then enter the MTN MoMo number that will pay.</Text>
    <AppCard style={styles.summaryCard}>
      <Text style={styles.rowTitle}>School fees · {account.studentName}</Text>
      {selected.map((fee) => <View key={fee.id} style={styles.summaryRow}><Text style={styles.cardLabel}>{fee.name}</Text><Text style={styles.summaryValue}>{formatAmount(fee.amount)}</Text></View>)}
      <View style={styles.summaryRule} />
      <View style={styles.summaryRow}><Text style={styles.summaryStrong}>Total to pay</Text><Text style={styles.summaryTotal}>{formatAmount(amount)}</Text></View>
    </AppCard>
    <SectionTitle title="Choose a payment method" />
    {methods.map((item) => (
      <Pressable key={item.name} disabled={busy || !item.available} style={[styles.methodRow, method === item.name && styles.methodSelected, !item.available && { opacity: 0.5 }]} onPress={() => setMethod(item.name)}>
        <View style={styles.iconTile}><Ionicons name={item.icon} size={20} color={colors.blue} /></View>
        <Text style={styles.rowTitle}>{item.name}{item.available ? '' : '  (coming soon)'}</Text>
        <View style={[styles.radio, method === item.name && styles.radioSelected]}>{method === item.name ? <View style={styles.radioDot} /> : null}</View>
      </Pressable>
    ))}
    <Field label="MTN MoMo number" value={phone} onChangeText={setPhone} placeholder="e.g. 670 00 00 01" keyboardType="phone-pad" />
    {phase === 'waiting' ? (
      <View style={styles.securityNotice}>
        <ActivityIndicator color={colors.blue} />
        <Text style={styles.noticeText}>Check your phone for the MTN MoMo prompt and enter your PIN to approve. No prompt? Dial *126# to approve the pending payment.</Text>
      </View>
    ) : (
      <View style={styles.securityNotice}><Ionicons name="information-circle-outline" size={18} color="#55708F" /><Text style={styles.noticeText}>You will get a MoMo prompt on this number to approve the payment.</Text></View>
    )}
    {error ? <Text style={[styles.smallMuted, { color: colors.red, marginBottom: 10 }]}>{error}</Text> : null}
    <PrimaryButton title={phase === 'starting' ? 'Sending request…' : phase === 'waiting' ? 'Waiting for approval…' : 'Pay now'} icon={busy ? undefined : 'arrow-forward'} disabled={busy || !amount} onPress={pay} />
    {!amount ? <Text style={styles.smallMuted}>Select at least one fee to continue.</Text> : null}
  </Page>;
}

export function PaymentResultScreen({ route, navigation }) {
  const { payment } = route.params;
  const status = payment.status || 'Successful';
  const ok = status === 'Successful'; const pending = status === 'Pending';
  const tint = ok ? colors.greenTint : pending ? '#FFF5DF' : colors.redTint;
  const tone = ok ? colors.green : pending ? '#A76A00' : colors.red;
  return <Page contentStyle={styles.resultPage}>
    <View style={[styles.successIcon, { backgroundColor: tint }]}><Ionicons name={ok ? 'checkmark' : pending ? 'time-outline' : 'close'} size={34} color={tone} /></View>
    <Text style={styles.resultTitle}>{ok ? 'Payment successful' : pending ? 'Payment pending' : 'Payment failed'}</Text>
    <Text style={styles.resultSub}>{ok ? 'Your MTN MoMo payment was confirmed. A receipt is in your history.' : pending ? 'We have not received your approval yet. If you approved it, do not pay again: keep the reference below and show it at the school office.' : `${friendlyReason(payment.reason)} You were not charged.`}</Text>
    <AppCard style={styles.resultCard}>
      <View style={styles.summaryRow}><Text style={styles.cardLabel}>Amount</Text><Text style={styles.summaryTotal}>{formatAmount(payment.amount)}</Text></View>
      <View style={styles.summaryRow}><Text style={styles.cardLabel}>Payment method</Text><Text style={styles.summaryValue}>{payment.method}</Text></View>
      <View style={styles.summaryRow}><Text style={styles.cardLabel}>{payment.transactionId ? 'MTN transaction ID' : 'Reference'}</Text><Text style={styles.summaryValue}>{payment.reference}</Text></View>
      <View style={styles.summaryRow}><Text style={styles.cardLabel}>Status</Text><StatusPill label={status} pending={!ok} /></View>
    </AppCard>
    <PrimaryButton title="Back to home" onPress={() => navigation.navigate('MainTabs', { screen: 'Home' })} />
  </Page>;
}

export function ProfileDetailScreen({ route, navigation, user }) {
  const config = {
    PersonalInformation: {
      title: 'Personal information',
      icon: 'person-outline',
      rows: [
        ['Full name', user.name],
        ['Email address', user.email || 'parent@schoolpay.demo'],
        ['Account type', 'Parent / guardian'],
      ],
    },

    LinkedStudents: {
      title: 'Linked students',
      icon: 'school-outline',
      rows: [
        ['Student name', account.studentName],
        ['Student ID', account.studentId],
        ['Class', account.className],
        ['Academic year', account.academicYear],
      ],
    },

    SecurityPrivacy: {
      title: 'Security & privacy',
      icon: 'shield-checkmark-outline',
      rows: [
        ['Password', '••••••••'],
        ['Account verification', 'Verified'],
        ['Sign-in activity', 'Demo account'],
      ],
    },

    Notifications: {
      title: 'Notifications',
      icon: 'notifications-outline',
      rows: [
        ['Payment reminders', 'Enabled'],
        ['Payment receipts', 'Enabled'],
        ['School announcements', 'Enabled'],
      ],
    },
  }[route.name] || {
    title: 'Details',
    icon: 'information-circle-outline',
    rows: [],
  };

  const [enabled, setEnabled] = useState({});

  return (
    <Page>
      <View style={styles.simpleTop}>
        <Pressable onPress={() => navigation.goBack()}>
          <Ionicons
            name="arrow-back"
            size={22}
            color={colors.navy}
          />
        </Pressable>

        <Text style={styles.centerTitle}>
          {config.title}
        </Text>

        <View style={{ width: 22 }} />
      </View>

      <AppCard style={styles.detailCard}>
        <View style={styles.detailIcon}>
          <Ionicons
            name={config.icon}
            size={23}
            color={colors.blue}
          />
        </View>

        {config.rows.map(([label, value]) => {
          const isEnabled = enabled[label] !== false;

          return (
            <View key={label} style={styles.detailRow}>
              <Text style={styles.cardLabel}>
                {label}
              </Text>

              {route.name === 'Notifications' ? (
                <Pressable
                  onPress={() =>
                    setEnabled(previous => ({
                      ...previous,
                      [label]: !isEnabled,
                    }))
                  }
                  style={[
                    styles.switchTrack,
                    isEnabled && styles.switchOn,
                  ]}
                >
                  <View
                    style={[
                      styles.switchKnob,
                      isEnabled && styles.knobOn,
                    ]}
                  />
                </Pressable>
              ) : (
                <Text style={styles.summaryValue}>
                  {value}
                </Text>
              )}
            </View>
          );
        })}
      </AppCard>

      <Text style={styles.demoNote}>
        Information is stored only in this app session for demonstration.
      </Text>
    </Page>
  );
}

export function TransactionDetailsScreen({ route, navigation }) {
  const { item } = route.params;
  return <Page><View style={styles.simpleTop}><Pressable onPress={() => navigation.goBack()}><Ionicons name="arrow-back" size={22} color={colors.navy} /></Pressable><Text style={styles.centerTitle}>Payment details</Text><View style={{ width: 22 }} /></View><AppCard style={styles.detailCard}><View style={styles.detailIcon}><Ionicons name="receipt-outline" size={23} color={colors.blue} /></View><Text style={styles.transactionDetailName}>{item.name}</Text><Text style={styles.transactionDetailDate}>{item.date}</Text><View style={styles.summaryRule} /><View style={styles.detailRow}><Text style={styles.cardLabel}>Amount</Text><Text style={styles.summaryValue}>{formatAmount(item.amount)}</Text></View><View style={styles.detailRow}><Text style={styles.cardLabel}>Payment method</Text><Text style={styles.summaryValue}>{item.method}</Text></View><View style={styles.detailRow}><Text style={styles.cardLabel}>Reference</Text><Text style={styles.summaryValue}>{item.id}</Text></View><View style={styles.detailRow}><Text style={styles.cardLabel}>Status</Text><StatusPill label={item.status} pending={item.status === 'Pending'} /></View></AppCard><OutlineButton title="Download receipt" icon="download-outline" onPress={() => Alert.alert('Demo only', 'Receipt export is not connected in this frontend.')} /></Page>;
}

const styles = StyleSheet.create({
  flex: { flex: 1 }, page: { flex: 1, backgroundColor: colors.white }, safePage: { flex: 1, backgroundColor: colors.white }, pageContent: { paddingHorizontal: 20, paddingTop: 18, paddingBottom: 30 },
  pageHeading: { minHeight: 70, marginBottom: 16, justifyContent: 'center' }, headingRow: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }, eyebrow: { fontSize: 11, color: colors.muted, marginBottom: 7 }, pageTitle: { color: colors.navy, fontSize: 24, fontWeight: '500', letterSpacing: -0.4 },
  studentRow: { minHeight: 64, borderWidth: 1, borderColor: colors.border, borderRadius: 15, paddingHorizontal: 12, flexDirection: 'row', gap: 10, alignItems: 'center', marginBottom: 16 }, iconTile: { width: 38, height: 38, borderRadius: 11, backgroundColor: colors.blueTint, alignItems: 'center', justifyContent: 'center' }, flex: { flex: 1 }, rowTitle: { color: colors.navy, fontSize: 12, fontWeight: '700' }, smallMuted: { color: colors.muted, fontSize: 10, marginTop: 4 }, tinyMuted: { color: colors.muted, fontSize: 8, marginTop: 4 },
  balanceCard: { padding: 16, marginBottom: 28 }, balanceTop: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }, cardLabel: { color: colors.muted, fontSize: 10 }, duePill: { backgroundColor: colors.greenTint, borderRadius: 20, paddingHorizontal: 9, paddingVertical: 5 }, dueText: { color: colors.green, fontSize: 9, fontWeight: '600' }, balanceAmount: { fontSize: 27, fontWeight: '700', color: colors.navy, letterSpacing: -0.7, marginTop: 12, marginBottom: 25 }, progressMeta: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }, progressValue: { color: colors.green, fontSize: 11, fontWeight: '700' }, progressTrack: { height: 6, backgroundColor: '#E7ECF3', borderRadius: 10, overflow: 'hidden', marginTop: 8, marginBottom: 17 }, progressFill: { height: '100%', backgroundColor: colors.green, borderRadius: 10 }, balanceStats: { flexDirection: 'row', marginBottom: 17 }, statCell: { flex: 1, paddingRight: 12 }, statValue: { color: colors.navy, fontSize: 11, fontWeight: '700', marginTop: 7 }, listCard: { paddingHorizontal: 12, paddingVertical: 0, marginBottom: 14 },
  transactionRow: { flexDirection: 'row', alignItems: 'center', minHeight: 66, gap: 10, paddingVertical: 10 }, transactionMain: { flex: 1, minWidth: 0 }, transactionEnd: { alignItems: 'flex-end', gap: 5 }, amountSmall: { color: colors.navy, fontSize: 10, fontWeight: '700' }, homeFooter: { textAlign: 'center', color: colors.muted, fontSize: 9, marginTop: 18, marginBottom: 8 }, simpleTop: { height: 44, marginBottom: 16, flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }, centerTitle: { color: colors.navy, fontSize: 16, fontWeight: '500', textAlign: 'center', flex: 1 }, payingCard: { flexDirection: 'row', alignItems: 'center', gap: 12, marginBottom: 28 },
  feeList: { padding: 0, marginBottom: 14 }, feeRow: { minHeight: 63, flexDirection: 'row', alignItems: 'center', gap: 12, paddingHorizontal: 12 }, rowDivider: { borderBottomWidth: 1, borderBottomColor: colors.border }, checkbox: { width: 20, height: 20, borderRadius: 6, borderWidth: 1.5, borderColor: '#B6C3D4', alignItems: 'center', justifyContent: 'center' }, checked: { backgroundColor: colors.blue, borderColor: colors.blue }, securityNotice: { backgroundColor: '#F4F7FB', padding: 12, borderRadius: 12, flexDirection: 'row', gap: 9, alignItems: 'center', marginBottom: 16 }, noticeText: { color: '#61738E', fontSize: 10, flex: 1, lineHeight: 15 }, summaryCard: { marginBottom: 18 }, summaryRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', marginVertical: 7, gap: 8 }, summaryValue: { color: colors.navy, fontSize: 11, fontWeight: '700' }, freeText: { color: colors.green, fontSize: 11, fontWeight: '600' }, summaryRule: { height: 1, backgroundColor: colors.border, marginVertical: 7 }, summaryStrong: { color: colors.navy, fontSize: 11, fontWeight: '700' }, summaryTotal: { color: colors.navy, fontSize: 17, fontWeight: '700' }, stickyAction: { backgroundColor: colors.white, paddingHorizontal: 20, paddingTop: 10, paddingBottom: 14, borderTopWidth: 1, borderTopColor: '#EEF1F5' },
  downloadButton: { width: 40, height: 40, borderRadius: 12, borderColor: colors.border, borderWidth: 1, alignItems: 'center', justifyContent: 'center' }, yearCard: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', marginBottom: 18 }, yearAmount: { fontSize: 20, color: colors.navy, fontWeight: '700', marginTop: 8 }, filterRow: { flexDirection: 'row', gap: 8, marginBottom: 20 }, filterChip: { height: 32, borderRadius: 20, paddingHorizontal: 14, borderWidth: 1, borderColor: colors.border, justifyContent: 'center' }, filterActive: { backgroundColor: colors.blue, borderColor: colors.blue }, filterText: { fontSize: 10, color: colors.muted }, filterTextActive: { color: colors.white, fontWeight: '700' }, yearHeading: { flexDirection: 'row', justifyContent: 'space-between', marginBottom: 10 }, historyList: { paddingHorizontal: 12, paddingVertical: 0 }, emptyCard: { minHeight: 150, alignItems: 'center', justifyContent: 'center', gap: 8 }, emptyTitle: { color: colors.navy, fontSize: 14, fontWeight: '600' },
  profileCard: { minHeight: 190, alignItems: 'center', justifyContent: 'center', marginBottom: 18, gap: 8 }, profileName: { color: colors.navy, fontSize: 18, fontWeight: '500', marginTop: 3 }, profileEmail: { color: colors.muted, fontSize: 9, marginBottom: 3 }, profileOptions: { padding: 0, marginBottom: 18 }, profileOption: { minHeight: 60, flexDirection: 'row', alignItems: 'center', paddingHorizontal: 12, gap: 10 }, detailIntro: { color: colors.muted, fontSize: 12, lineHeight: 18, marginBottom: 18 }, methodRow: { minHeight: 62, borderRadius: 14, borderWidth: 1, borderColor: colors.border, flexDirection: 'row', alignItems: 'center', gap: 12, padding: 11, marginBottom: 10 }, methodSelected: { borderColor: colors.blue, backgroundColor: '#F8FAFF' }, radio: { width: 19, height: 19, borderWidth: 1.5, borderColor: '#A6B4C6', borderRadius: 12, alignItems: 'center', justifyContent: 'center', marginLeft: 'auto' }, radioSelected: { borderColor: colors.blue }, radioDot: { width: 9, height: 9, borderRadius: 5, backgroundColor: colors.blue }, resultPage: { flexGrow: 1, justifyContent: 'center' }, successIcon: { width: 68, height: 68, borderRadius: 34, backgroundColor: colors.greenTint, alignItems: 'center', justifyContent: 'center', alignSelf: 'center', marginBottom: 18 }, resultTitle: { color: colors.navy, fontSize: 23, fontWeight: '600', textAlign: 'center' }, resultSub: { color: colors.muted, fontSize: 12, lineHeight: 18, textAlign: 'center', marginTop: 8, marginBottom: 24, paddingHorizontal: 12 }, resultCard: { marginBottom: 18 }, detailCard: { padding: 18, marginBottom: 18 }, detailIcon: { width: 46, height: 46, backgroundColor: colors.blueTint, borderRadius: 14, alignItems: 'center', justifyContent: 'center', alignSelf: 'center', marginBottom: 16 }, detailRow: { minHeight: 47, flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', gap: 12, borderBottomWidth: 1, borderBottomColor: '#EEF1F5' }, switchTrack: { width: 42, height: 24, borderRadius: 15, backgroundColor: '#D7DFE9', padding: 3, justifyContent: 'center' }, switchOn: { backgroundColor: '#B7CDFC' }, switchKnob: { width: 18, height: 18, borderRadius: 10, backgroundColor: colors.white }, knobOn: { alignSelf: 'flex-end', backgroundColor: colors.blue }, demoNote: { color: colors.muted, fontSize: 10, textAlign: 'center', marginTop: 8 }, transactionDetailName: { color: colors.navy, fontSize: 17, fontWeight: '600', textAlign: 'center' }, transactionDetailDate: { color: colors.muted, fontSize: 11, textAlign: 'center', marginTop: 7, marginBottom: 16 },
});
