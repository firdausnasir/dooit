// Icons of Framework7, only the ones that are used.
import home from 'framework7-icons/svg/house_fill.svg';
import cards from 'framework7-icons/svg/creditcard_fill.svg';
import settings from 'framework7-icons/svg/gear_alt_fill.svg';
import plus from 'framework7-icons/svg/plus.svg';
import check from 'framework7-icons/svg/checkmark_circle_fill.svg';
import warn from 'framework7-icons/svg/exclamationmark_triangle_fill.svg';
import ask from 'framework7-icons/svg/question_circle_fill.svg';
import file from 'framework7-icons/svg/doc_text_fill.svg';
import compare from 'framework7-icons/svg/arrow_right_arrow_left.svg';
import bin from 'framework7-icons/svg/trash.svg';
import edit from 'framework7-icons/svg/pencil.svg';
import lock from 'framework7-icons/svg/lock_fill.svg';
import save from 'framework7-icons/svg/arrow_down_to_line.svg';
import down from 'framework7-icons/svg/chevron_down.svg';
import list from 'framework7-icons/svg/list_bullet.svg';
import calendar from 'framework7-icons/svg/calendar.svg';
import moon from 'framework7-icons/svg/moon_fill.svg';
import tag from 'framework7-icons/svg/tag_fill.svg';
import server from 'framework7-icons/svg/tray_full_fill.svg';
import phone from 'framework7-icons/svg/device_phone_portrait.svg';
import bank from 'framework7-icons/svg/building_columns_fill.svg';
import later from 'framework7-icons/svg/clock_fill.svg';
import heart from 'framework7-icons/svg/heart_fill.svg';
import health from 'framework7-icons/svg/bandage_fill.svg';
import food from 'framework7-icons/svg/cart_fill.svg';
import bolt from 'framework7-icons/svg/bolt_fill.svg';
import repeat from 'framework7-icons/svg/play_rectangle_fill.svg';
import car from 'framework7-icons/svg/car_fill.svg';
import plane from 'framework7-icons/svg/airplane.svg';
import game from 'framework7-icons/svg/gamecontroller_fill.svg';
import book from 'framework7-icons/svg/book_fill.svg';
import bag from 'framework7-icons/svg/bag_fill.svg';
import cash from 'framework7-icons/svg/money_dollar_circle_fill.svg';
import other from 'framework7-icons/svg/ellipsis.svg';

export const ICONS = { home, cards, settings, plus, check, warn, ask, file, compare, bin, edit, lock, save, down, list, calendar, moon, tag, server, phone, bank, later, heart, health, food, bolt, repeat, car, plane, game, book, bag, cash, other };

const CATEGORIES = {
  Loans: 'bank', 'Pay later and instalments': 'later', Giving: 'heart', 'Food and groceries': 'food', Health: 'health', Bills: 'bolt', Subscriptions: 'repeat',
  Transport: 'car', Travel: 'plane', Fun: 'game', Education: 'book', Shopping: 'bag', 'Cash and transfers': 'cash', 'Bank fees': 'bank',
};
export const iconOf = (category) => CATEGORIES[category] ?? 'other';
