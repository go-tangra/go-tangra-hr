// Signing settings helpers of an absence type.
import type { SigningSettings, SigningTemplate } from '@/api/types'

/**
 * Assigns the template parties neither the employee nor the approver takes to
 * the approver, in template order: the approver signs again with another
 * certificate (e.g. the company USB token). The signing module needs a signer
 * for every party, so no party is left out; with none left the key is dropped.
 */
export function withExtras(s: SigningSettings, t: Pick<SigningTemplate, 'parties'> | undefined): SigningSettings {
  const extra = (t?.parties ?? []).map((p) => p.id).filter((id) => id !== s.employee_party && id !== s.approver_party)
  const out: SigningSettings = { ...s }
  if (extra.length) out.approver_extra_parties = extra
  else delete out.approver_extra_parties
  return out
}
