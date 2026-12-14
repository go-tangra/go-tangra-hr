import { describe, expect, it } from 'vitest'
import type { SigningSettings, SigningTemplate } from '@/api/types'
import { partyCertificate, partyLabel, withExtras } from '@/utils/signing'

const tpl = (...ids: string[]) => ({ parties: ids.map((id) => ({ id, name: id.toUpperCase() })) }) as Pick<SigningTemplate, 'parties'>
const base: SigningSettings = { template_id: 't1', employee_party: 'p1', approver_party: 'p2', fields: {} }

describe('signing settings', () => {
  it('gives the remaining parties to the approver, in template order', () => {
    expect(withExtras(base, tpl('p1', 'p2', 'p3', 'p4')).approver_extra_parties).toEqual(['p3', 'p4'])
    expect(withExtras({ ...base, approver_party: 'p3' }, tpl('p1', 'p2', 'p3')).approver_extra_parties).toEqual(['p2'])
  })

  it('drops the key with a two-party template (unchanged settings)', () => {
    expect(withExtras({ ...base, approver_extra_parties: ['p3'] }, tpl('p1', 'p2'))).toEqual(base)
    expect(withExtras(base, undefined)).toEqual(base)
  })
})

describe('party certificate', () => {
  const p = (method: '' | 'qes' | 'local_certificate', hint = '') => ({ id: 'p3', name: 'Company', method, hint })

  it('names the required certificate with its hint', () => {
    expect(partyCertificate(p('qes', 'red company token'))).toBe('USB token or card (red company token)')
    expect(partyCertificate(p('local_certificate'))).toBe('system certificate')
    expect(partyCertificate(p('', 'any of yours'))).toBe('any of yours')
    expect(partyCertificate(p(''))).toBe('')
    expect(partyCertificate(undefined)).toBe('')
  })

  it('labels a party in the select', () => {
    expect(partyLabel(p('qes'))).toBe('Company · USB token or card')
    expect(partyLabel(p(''))).toBe('Company')
  })
})
