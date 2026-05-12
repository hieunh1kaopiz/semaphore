<template>
  <v-chip v-if="status" style="font-weight: bold;" :color="getStatusColor(status)">
    <v-icon v-if="status !== 'running'" left>{{ getStatusIcon(status) }}</v-icon>
    <IndeterminateProgressCircular v-else style="margin-left: -5px;" />
    {{ humanizeStatus(status) }}
  </v-chip>
</template>
<script>
import IndeterminateProgressCircular from '@/components/IndeterminateProgressCircular.vue';

const TaskStatus = Object.freeze({
  WAITING: 'waiting',
  STARTING: 'starting',
  WAITING_CONFIRMATION: 'waiting_confirmation',
  CONFIRMED: 'confirmed',
  REJECTED: 'rejected',
  RUNNING: 'running',
  SUCCESS: 'success',
  ERROR: 'error',
  STOPPING: 'stopping',
  STOPPED: 'stopped',
});

export default {
  components: { IndeterminateProgressCircular },
  props: {
    status: String,
    japaneseLabels: {
      type: Boolean,
      default: false,
    },
  },

  methods: {
    getStatusIcon(status) {
      switch (status) {
        case TaskStatus.WAITING:
          return 'mdi-alarm';
        case TaskStatus.STARTING:
          return 'mdi-play-circle';
        case TaskStatus.RUNNING:
          return '';
        case TaskStatus.SUCCESS:
          return 'mdi-check-circle';
        case TaskStatus.ERROR:
          return 'mdi-information';
        case TaskStatus.STOPPING:
          return 'mdi-stop-circle';
        case TaskStatus.STOPPED:
          return 'mdi-stop-circle';
        case TaskStatus.CONFIRMED:
          return 'mdi-check-circle';
        case TaskStatus.WAITING_CONFIRMATION:
          return 'mdi-pause-circle';
        default:
          throw new Error(`Unknown task status ${status}`);
      }
    },

    humanizeStatus(status) {
      const en = {
        [TaskStatus.WAITING]: 'Waiting',
        [TaskStatus.STARTING]: 'Starting...',
        [TaskStatus.RUNNING]: 'Running',
        [TaskStatus.SUCCESS]: 'Success',
        [TaskStatus.ERROR]: 'Failed',
        [TaskStatus.STOPPING]: 'Stopping...',
        [TaskStatus.STOPPED]: 'Stopped',
        [TaskStatus.CONFIRMED]: 'Confirmed',
        [TaskStatus.WAITING_CONFIRMATION]: 'Waiting confirmation',
      };

      const ja = {
        [TaskStatus.WAITING]: '待機中',
        [TaskStatus.STARTING]: '開始中...',
        [TaskStatus.RUNNING]: '実行中',
        [TaskStatus.SUCCESS]: '成功',
        [TaskStatus.ERROR]: '失敗',
        [TaskStatus.STOPPING]: '停止中...',
        [TaskStatus.STOPPED]: '停止済み',
        [TaskStatus.CONFIRMED]: '承認済み',
        [TaskStatus.WAITING_CONFIRMATION]: '承認待ち',
      };

      const dict = this.japaneseLabels ? ja : en;

      switch (status) {
        case TaskStatus.WAITING:
          return dict[TaskStatus.WAITING];
        case TaskStatus.STARTING:
          return dict[TaskStatus.STARTING];
        case TaskStatus.RUNNING:
          return dict[TaskStatus.RUNNING];
        case TaskStatus.SUCCESS:
          return dict[TaskStatus.SUCCESS];
        case TaskStatus.ERROR:
          return dict[TaskStatus.ERROR];
        case TaskStatus.STOPPING:
          return dict[TaskStatus.STOPPING];
        case TaskStatus.STOPPED:
          return dict[TaskStatus.STOPPED];
        case TaskStatus.CONFIRMED:
          return dict[TaskStatus.CONFIRMED];
        case TaskStatus.WAITING_CONFIRMATION:
          return dict[TaskStatus.WAITING_CONFIRMATION];
        default:
          throw new Error(`Unknown task status ${status}`);
      }
    },

    getStatusColor(status) {
      switch (status) {
        case TaskStatus.WAITING:
          return '';
        case TaskStatus.STARTING:
          return 'warning';
        case TaskStatus.RUNNING:
          return 'primary';
        case TaskStatus.SUCCESS:
          return 'success';
        case TaskStatus.ERROR:
          return 'error';
        case TaskStatus.STOPPING:
          return '';
        case TaskStatus.STOPPED:
          return '';
        case TaskStatus.CONFIRMED:
          return 'warning';
        case TaskStatus.WAITING_CONFIRMATION:
          return 'warning';
        default:
          throw new Error(`Unknown task status ${status}`);
      }
    },
  },
};
</script>
