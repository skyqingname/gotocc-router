import resellerSites from '../../../reseller-sites.json'

// 主站邀请链接要打开主站注册页：客户站只收站长邀请码，在客户站打开时换成对应的主站地址（根目录 reseller-sites.json）。
export function mainSiteOrigin(): string {
  const origin = window.location.origin
  const site = resellerSites.sites.find(item => item.enabled && item.customer_origin === origin)
  return site ? site.primary_origin : origin
}
