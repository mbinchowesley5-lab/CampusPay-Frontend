import React, { useMemo, useState } from 'react';
import { NavigationContainer, DefaultTheme } from '@react-navigation/native';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import { Ionicons } from '@expo/vector-icons';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { StatusBar } from 'expo-status-bar';
import { Alert } from 'react-native';
import { LoginScreen, CreateAccountScreen, ForgotPasswordScreen } from './src/screens/AuthScreens';
import { HomeScreen, PaymentsScreen, HistoryScreen, ProfileScreen, PaymentReviewScreen, PaymentResultScreen, ProfileDetailScreen, TransactionDetailsScreen } from './src/screens/MainScreens';
import { account, initialFees, initialTransactions } from './src/data';
import { colors } from './src/theme';

const AuthStack = createNativeStackNavigator();
const RootStack = createNativeStackNavigator();
const Tab = createBottomTabNavigator();
const navigationTheme = { ...DefaultTheme, colors: { ...DefaultTheme.colors, background: colors.white, card: colors.white, text: colors.navy, border: colors.border, primary: colors.blue } };

function AuthNavigator({ onLogin, onCreateAccount }) {
  return <AuthStack.Navigator screenOptions={{ headerShown: false, animation: 'slide_from_right' }}><AuthStack.Screen name="Login">{(props) => <LoginScreen {...props} onLogin={onLogin} />}</AuthStack.Screen><AuthStack.Screen name="CreateAccount">{(props) => <CreateAccountScreen {...props} onCreateAccount={onCreateAccount} />}</AuthStack.Screen><AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} /></AuthStack.Navigator>;
}

function MainTabs({ user, transactions, completedAmount, selectedIds, fees, toggleFee, onLogout, onContinuePayment }) {
  const icons = { Home: 'home-outline', Payments: 'wallet-outline', History: 'time-outline', Profile: 'person-outline' };
  return <Tab.Navigator screenOptions={({ route }) => ({ headerShown: false, tabBarActiveTintColor: colors.blue, tabBarInactiveTintColor: '#8391A8', tabBarLabelStyle: { fontSize: 9, marginTop: 1, marginBottom: 2 }, tabBarIcon: ({ color, size, focused }) => <Ionicons name={focused && route.name === 'Payments' ? 'wallet' : focused && route.name === 'Home' ? 'home' : focused && route.name === 'History' ? 'time' : focused && route.name === 'Profile' ? 'person' : icons[route.name]} size={size} color={color} />, tabBarStyle: { height: 68, paddingTop: 8, paddingBottom: 7, borderTopColor: '#E8EDF4', backgroundColor: colors.white, elevation: 5 } })}><Tab.Screen name="Home">{(props) => <HomeScreen {...props} transactions={transactions} completedAmount={completedAmount} />}</Tab.Screen><Tab.Screen name="Payments">{(props) => <PaymentsScreen {...props} fees={fees} selectedIds={selectedIds} toggleFee={toggleFee} onContinue={onContinuePayment} />}</Tab.Screen><Tab.Screen name="History">{(props) => <HistoryScreen {...props} transactions={transactions} />}</Tab.Screen><Tab.Screen name="Profile">{(props) => <ProfileScreen {...props} user={user} onLogout={onLogout} />}</Tab.Screen></Tab.Navigator>;
}

function MainNavigator({ user, transactions, completedAmount, selectedIds, fees, toggleFee, onLogout, finishPayment }) {
  return <RootStack.Navigator screenOptions={{ headerShown: false, animation: 'slide_from_right', contentStyle: { backgroundColor: colors.white } }}><RootStack.Screen name="MainTabs">{({ navigation }) => <MainTabs user={user} transactions={transactions} completedAmount={completedAmount} selectedIds={selectedIds} fees={fees} toggleFee={toggleFee} onLogout={onLogout} onContinuePayment={() => navigation.navigate('PaymentReview')} />}</RootStack.Screen><RootStack.Screen name="PaymentReview">{({ navigation }) => <PaymentReviewScreen navigation={navigation} fees={fees} selectedIds={selectedIds} user={user} onPaymentComplete={(data) => { const payment = finishPayment(data); navigation.replace('PaymentResult', { payment }); }} />}</RootStack.Screen><RootStack.Screen name="PaymentResult" component={PaymentResultScreen} /><RootStack.Screen name="PersonalInformation">{(props) => <ProfileDetailScreen {...props} user={user} />}</RootStack.Screen><RootStack.Screen name="LinkedStudents">{(props) => <ProfileDetailScreen {...props} user={user} />}</RootStack.Screen><RootStack.Screen name="SecurityPrivacy">{(props) => <ProfileDetailScreen {...props} user={user} />}</RootStack.Screen><RootStack.Screen name="Notifications">{(props) => <ProfileDetailScreen {...props} user={user} />}</RootStack.Screen><RootStack.Screen name="TransactionDetails" component={TransactionDetailsScreen} /></RootStack.Navigator>;
}

export default function App() {
  const [user, setUser] = useState(null);
  const [selectedIds, setSelectedIds] = useState(initialFees.map((fee) => fee.id));
  const [transactions, setTransactions] = useState(initialTransactions);
  const [completedAmount, setCompletedAmount] = useState(0);
  const [paidFeeIds, setPaidFeeIds] = useState([]);
  const fees = useMemo(() => initialFees.filter((fee) => !paidFeeIds.includes(fee.id)), [paidFeeIds]);

  const signIn = (email, name = account.parentName) => setUser({ name, email });
  const toggleFee = (id) => setSelectedIds((current) => current.includes(id) ? current.filter((item) => item !== id) : [...current, id]);
  const completePayment = (data) => {
    const now = new Date(); const reference = data.transactionId || `CP-${String(now.getTime()).slice(-8)}`;
    const date = `${now.toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric' })} • ${now.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })}`;
    const payment = { ...data, reference, date };
    const transaction = { id: reference, name: data.fees.length === 1 ? data.fees[0].name : 'School fees payment', date, method: data.method, amount: data.amount, status: 'Successful' };
    setTransactions((current) => [transaction, ...current]); setCompletedAmount((current) => current + data.amount);
    const paidIds = data.fees.map((fee) => fee.id); setPaidFeeIds((current) => [...new Set([...current, ...paidIds])]); setSelectedIds((current) => current.filter((id) => !paidIds.includes(id)));
    return payment;
  };

  // Turns the server's final answer into the object the result screen shows.
  // Balances and history only change when MTN really confirmed the payment.
  const finishPayment = ({ result, ...data }) => {
    if (result.status === 'SUCCESSFUL') return completePayment({ ...data, transactionId: result.financialTransactionId || result.referenceId });
    const now = new Date();
    return { ...data, status: result.status === 'FAILED' ? 'Failed' : 'Pending', reason: result.reason, reference: result.referenceId, date: now.toLocaleString('en-GB') };
  };

  return <SafeAreaProvider><StatusBar style="dark" backgroundColor={colors.white} /><NavigationContainer theme={navigationTheme}>{user ? <MainNavigator user={user} transactions={transactions} completedAmount={completedAmount} selectedIds={selectedIds} fees={fees} toggleFee={toggleFee} onLogout={() => Alert.alert('Log out', 'Are you sure you want to log out?', [{ text: 'Cancel', style: 'cancel' }, { text: 'Log out', style: 'destructive', onPress: () => setUser(null) }])} finishPayment={finishPayment} /> : <AuthNavigator onLogin={(email) => signIn(email)} onCreateAccount={(name, email) => signIn(email, name)} />}</NavigationContainer></SafeAreaProvider>;
}
