import { computed } from 'vue'
import { useUserView } from '@/composables/useUserView'
import defaults from '../../../reseller-defaults.json'
import navigationLinks from '../../../navigation-links.json'

// 站长客户看不到的页面和外链，唯一来源是根目录 reseller-defaults.json：
// 平台充值、签到、站长中心与代理返利、管理员自定义菜单，以及指向主站品牌、按平台余额付费的外链（走进画布）。
const hiddenLinks: string[] = defaults.customer_hidden_navigation_links.map(key => navigationLinks[key as keyof typeof navigationLinks])

export function isCustomerHiddenPage(path: string): boolean {
  const pathname = path.split('?')[0]!
  return defaults.customer_hidden_routes.some(route => pathname === route || pathname.startsWith(`${route}/`))
    || defaults.customer_hidden_route_prefixes.some(prefix => pathname.startsWith(prefix))
    || hiddenLinks.includes(path)
}

// 按当前看的人判断（useUserView）：管理员代看时是被代看的用户，否则是登录的本人。
export function useResellerCustomer() {
  const view = useUserView()
  const customer = computed(() => view.user?.reseller_customer ?? null)
  const isCustomer = computed(() => customer.value !== null)
  const canVisit = (path: string) => !isCustomer.value || !isCustomerHiddenPage(path)
  return { customer, isCustomer, canVisit }
}
