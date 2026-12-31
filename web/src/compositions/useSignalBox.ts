import { ref, computed } from 'vue';

export type OperatingMode = 'live' | 'simulation' | 'replay' | 'audit';
export type ViewLevel = 'essential' | 'standard' | 'advanced' | 'expert';

const isSignalBoxOpen = ref<boolean>(false);
const operatingMode = ref<OperatingMode>('live');
const viewLevel = ref<ViewLevel>('standard');
const audienceView = ref<'clinician' | 'patient'>('clinician');

const clinicalAssuranceStats = ref({
  assuranceProfile: 'DCB0129-DCB0160 | FUTURE-AI | ISO-IEC-42001',
  did: 'did:web:gharra.symphonix.health:agents:fde-superpersona',
  careCovenant: 'symphonix-care-covenant-v1',
  goldenDatasetAccuracy: 0,
  zeroPhiSentryStatus: 'ACTIVE',
  redactionsCount: 0,
  selfHealingStats: {
    oomEscalations: 0,
    flakyRetries: 0,
    quarantinedAgents: 0,
  },
  csoSignoff: {
    required: true,
    user: 'PENDING_HUMAN_CSO',
    timestamp: '',
    merkleRoot: '',
  },
  cdrSample: {
    condition: 'Acute Coronary Syndrome Rule-Out',
    patientSummary:
      'Your heart tests and scans look reassuring. There is no evidence of sudden heart artery blockage today. We are monitoring your symptoms safely.',
    ruledOutDangers: ['ST-Elevation Myocardial Infarction (STEMI)', 'Aortic Dissection'],
    keyObservations: ['High-sensitivity Troponin T: < 5 ng/L (Normal)', '12-lead ECG: Normal sinus rhythm, no ST changes'],
    uncertaintyNotice: 'Slight residual muscular chest tenderness remains under observation. Clinical team reassessment in 2 hours.',
    clinicianRules: [
      'NICE NG185 Chest pain guideline logic v3.2',
      'GRACE 2.0 Risk Model calculated 6-month mortality < 1%',
      'L-CAID-10 Zero-Mock validation confirmed across Client Registry & Lab feed',
    ],
  },
});

export default function useSignalBox() {
  async function refreshFromBackend() {
    try {
      const resp = await fetch('/api/admin/safety-config/telemetry', { credentials: 'same-origin' });
      if (!resp.ok) {
        return;
      }
      const data = await resp.json();
      if (data?.telemetry) {
        clinicalAssuranceStats.value.redactionsCount = Math.round(data.telemetry.redactions_total ?? 0);
        clinicalAssuranceStats.value.selfHealingStats.flakyRetries = Math.round(data.telemetry.restarts_total ?? 0);
      }
      if (typeof data?.pre_golive_ready === 'boolean') {
        clinicalAssuranceStats.value.csoSignoff.required = !data.pre_golive_ready;
        clinicalAssuranceStats.value.csoSignoff.user = data.pre_golive_ready
          ? 'SIGNED_HUMAN_CSO'
          : data.sign_off_policy || 'PENDING_HUMAN_CSO';
      }
    } catch {
      // Non-admin or offline fallback keeps safe zero defaults
    }
  }

  function toggle() {
    isSignalBoxOpen.value = !isSignalBoxOpen.value;
    if (isSignalBoxOpen.value) {
      void refreshFromBackend();
    }
  }

  function open() {
    isSignalBoxOpen.value = true;
    void refreshFromBackend();
  }

  function close() {
    isSignalBoxOpen.value = false;
  }

  function setOperatingMode(mode: OperatingMode) {
    operatingMode.value = mode;
  }

  function setViewLevel(level: ViewLevel) {
    viewLevel.value = level;
  }

  function setAudienceView(audience: 'clinician' | 'patient') {
    audienceView.value = audience;
  }

  return {
    isOpen: computed(() => isSignalBoxOpen.value),
    operatingMode: computed(() => operatingMode.value),
    viewLevel: computed(() => viewLevel.value),
    audienceView: computed(() => audienceView.value),
    stats: computed(() => clinicalAssuranceStats.value),
    toggle,
    open,
    close,
    setOperatingMode,
    setViewLevel,
    setAudienceView,
  };
}
