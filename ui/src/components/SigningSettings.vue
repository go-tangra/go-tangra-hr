<script setup lang="ts">
// Signing settings of an absence type: the signing template, which of its
// parties is the employee and which the approver, and which template fields
// receive which leave value (prefilled when the document is sent).
import { computed, onMounted, ref } from 'vue'
import { UiAlert, UiSelect, type SelectOption } from '@go-tangra/ui'
import { api, describe } from '@/api/client'
import type { SigningSettings, SigningTemplate } from '@/api/types'
import { VALUE_KEYS } from '@/api/types'
import { VALUE_LABELS } from '@/utils/format'
import { partyCertificate, partyLabel, withExtras } from '@/utils/signing'

const model = defineModel<SigningSettings>({ required: true })
const templates = ref<SigningTemplate[]>([])
const error = ref('')

onMounted(async () => {
  try {
    templates.value = (await api<{ items: SigningTemplate[] }>('GET', 'signing/templates')).items ?? []
    // Settings saved before the template got another party: the approver takes it.
    const t = templates.value.find((x) => x.id === model.value.template_id)
    const next = t ? withExtras(model.value, t) : null
    if (next && JSON.stringify(next.approver_extra_parties ?? []) !== JSON.stringify(model.value.approver_extra_parties ?? [])) model.value = next
  } catch (e) {
    error.value = describe(e)
  }
})

const template = computed(() => templates.value.find((t) => t.id === model.value.template_id))
const templateOptions = computed<SelectOption[]>(() => templates.value.map((t) => ({ title: t.name, value: t.id })))
const partyOptions = computed<SelectOption[]>(() => (template.value?.parties ?? []).map((p) => ({ title: partyLabel(p), value: p.id })))
const valueOptions: SelectOption[] = VALUE_KEYS.map((k) => ({ title: VALUE_LABELS[k], value: k }))
const textFields = computed(() => (template.value?.fields ?? []).filter((f) => f.text_valued))

// Parties neither the employee nor the approver takes are signed by the approver too.
const extraNames = computed(() => (model.value.approver_extra_parties ?? []).map((id) => template.value?.parties.find((p) => p.id === id)?.name ?? id))

// Every signature in order, with the certificate its party requires.
const signatures = computed(() => {
  const t = template.value
  if (!t || !model.value.approver_extra_parties?.length) return []
  const at = (who: string, id: string) => {
    const p = t.parties.find((x) => x.id === id)
    return { who, id, name: p?.name ?? id, cert: partyCertificate(p) || 'any certificate' }
  }
  return [at('Employee', model.value.employee_party), ...[model.value.approver_party, ...model.value.approver_extra_parties].map((id) => at('Approver', id))]
})

function setTemplate(v: unknown): void {
  const t = templates.value.find((x) => x.id === v)
  model.value = withExtras({ template_id: String(v ?? ''), template_name: t?.name ?? '', employee_party: t?.parties[0]?.id ?? '',
    approver_party: t?.parties[1]?.id ?? '', fields: {} }, t)
}
function setParty(key: 'employee_party' | 'approver_party', v: unknown): void {
  model.value = withExtras({ ...model.value, [key]: String(v ?? '') }, template.value)
}
function setField(id: string, v: unknown): void {
  const fields = { ...model.value.fields }
  if (v) fields[id] = v as (typeof VALUE_KEYS)[number]
  else delete fields[id]
  model.value = { ...model.value, fields }
}
</script>

<template>
  <div class="flex flex-col gap-2 rounded-box border border-base-300 p-3" data-test="signing-settings">
    <UiAlert v-if="error" kind="warning">{{ error }}</UiAlert>
    <UiSelect id="signing-template" :model-value="model.template_id" label="Signing template" :options="templateOptions" required data-test="signing-template" @update:model-value="setTemplate" />
    <div v-if="template" class="grid grid-cols-2 gap-2">
      <UiSelect
        id="signing-employee" :model-value="model.employee_party" label="Employee signs as" :options="partyOptions" data-test="signing-employee"
        @update:model-value="setParty('employee_party', $event)"
      />
      <UiSelect
        id="signing-approver" :model-value="model.approver_party" label="Approver signs as" :options="partyOptions" data-test="signing-approver"
        @update:model-value="setParty('approver_party', $event)"
      />
    </div>
    <p v-if="extraNames.length" class="text-sm text-base-content/80" data-test="signing-approver-extra">
      The approver also signs as {{ extraNames.join(', then ') }}, each time with a different certificate.
    </p>
    <ol v-if="signatures.length" class="list-decimal pl-5 text-sm" data-test="signing-order">
      <li v-for="s in signatures" :key="s.id" :data-test="'signing-order-' + s.id">
        {{ s.who }} as {{ s.name }}: <span class="font-medium">{{ s.cert }}</span>
      </li>
    </ol>
    <div v-if="textFields.length" class="flex flex-col gap-1">
      <p class="text-sm font-medium">Prefill template fields</p>
      <UiSelect
        v-for="f in textFields" :id="'signing-field-' + f.id" :key="f.id" :model-value="model.fields[f.id] ?? ''" :label="f.name"
        :options="valueOptions" placeholder="Leave empty" clearable size="sm" :data-test="'signing-field-' + f.id" @update:model-value="setField(f.id, $event)"
      />
    </div>
  </div>
</template>
