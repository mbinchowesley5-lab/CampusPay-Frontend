export const colors = {
  blue: '#2563EB', blueDark: '#1D4ED8', blueTint: '#EFF6FF', navy: '#10213D', text: '#14233E',
  muted: '#71809A', faint: '#9AA8BC', border: '#DCE4EF', background: '#F3F5F9', white: '#FFFFFF',
  green: '#07966F', greenTint: '#E8F7F1', red: '#D14343', redTint: '#FFF0F0',
};

export const formatAmount = (amount) =>
  `${Math.max(0, Math.round(amount)).toLocaleString('fr-FR').replace(/\u202f/g, ' ')} FCFA`;
