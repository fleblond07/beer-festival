import dayjs, { type Dayjs } from 'dayjs'
import 'dayjs/locale/fr'

dayjs.locale('fr')

// The API serializes PostgreSQL DATE columns at midnight UTC. Preserve the
// calendar portion regardless of the visitor's time zone.
const paris = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Europe/Paris' })
const calendarDay = (date: string) => dayjs(date.slice(0, 10))
const today = () => dayjs(paris.format(new Date()))

export const formatDate = (date: string, format = 'DD MMMM YYYY'): string => {
  return calendarDay(date).format(format)
}

export const formatDateRange = (startDate: string, endDate: string): string => {
  const start = calendarDay(startDate)
  const end = calendarDay(endDate)

  if (start.isSame(end, 'day')) {
    return formatDate(startDate)
  }

  if (start.isSame(end, 'month')) {
    return `${start.format('DD')} - ${end.format('DD MMMM YYYY')}`
  }

  return `${start.format('DD MMMM')} - ${end.format('DD MMMM YYYY')}`
}

const dayLabel = (date: Dayjs): string => (date.date() === 1 ? '1er' : String(date.date()))

export const formatDateRangeProse = (startDate: string, endDate: string): string => {
  const start = calendarDay(startDate)
  const end = calendarDay(endDate)

  if (start.isSame(end, 'day')) {
    return `le ${dayLabel(start)} ${start.format('MMMM YYYY')}`
  }

  if (start.isSame(end, 'month')) {
    return `du ${dayLabel(start)} au ${dayLabel(end)} ${end.format('MMMM YYYY')}`
  }

  if (start.isSame(end, 'year')) {
    return `du ${dayLabel(start)} ${start.format('MMMM')} au ${dayLabel(end)} ${end.format('MMMM YYYY')}`
  }

  return `du ${dayLabel(start)} ${start.format('MMMM YYYY')} au ${dayLabel(end)} ${end.format('MMMM YYYY')}`
}

export const isUpcoming = (date: string): boolean => {
  return calendarDay(date).isAfter(today())
}

export const isPast = (date: string): boolean => {
  return calendarDay(date).isBefore(today())
}

export const daysUntil = (date: string): number => {
  return calendarDay(date).diff(today(), 'day')
}

export const getDaysUntilText = (date: string): string => {
  const days = daysUntil(date)

  if (days < 0) {
    return 'Terminé'
  }

  if (days === 0) {
    return "Aujourd'hui"
  }

  if (days === 1) {
    return 'Demain'
  }

  if (days < 7) {
    return `Dans ${days} jours`
  }

  if (days < 30) {
    const weeks = Math.floor(days / 7)
    return `Dans ${weeks} semaine${weeks > 1 ? 's' : ''}`
  }

  const months = Math.floor(days / 30)
  return `Dans ${months} mois`
}

export const isFinished = isPast

export const getFestivalStatusText = (startDate: string, endDate: string): string => {
  if (isFinished(endDate)) {
    return 'Terminé'
  }

  if (isPast(startDate)) {
    return 'En cours'
  }

  return getDaysUntilText(startDate)
}
