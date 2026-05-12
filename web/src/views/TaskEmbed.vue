<template>
  <v-app class="task-embed">
    <v-main>
      <div v-if="errorMessage" class="task-embed__error">
        <v-alert dense type="error" class="ma-0">{{ errorMessage }}</v-alert>
      </div>

      <TaskLogView
        v-else-if="item != null"
        :project-id="projectIdNum"
        :item="item"
        :system-info="systemInfo"
      />

      <v-skeleton-loader
        v-else
        class="task-embed__placeholder"
        type="
          table-heading,
          image,
          list-item-two-line,
          list-item-two-line,
          list-item-two-line,
          list-item-two-line"
      />
    </v-main>
  </v-app>
</template>

<style lang="scss">
.task-embed {
  background: transparent !important;
}
.task-embed .v-application--wrap {
  min-height: 100vh;
}
.task-embed .v-main {
  padding-top: 0px;
}
.task-embed .task-log-view {
  padding-top: 18px;
}
.task-embed .task-log-view__message {
  margin-top: 0;
}
.task-embed .task-log-view__status {
  margin-bottom: 0;
}
.task-embed__error {
  padding: 0 16px 16px;
}
.task-embed__placeholder {
  margin: 16px;
}
</style>

<script>
import axios from 'axios';
import TaskLogView from '@/components/TaskLogView.vue';

export default {
  components: { TaskLogView },

  props: {
    projectId: [String, Number],
    taskId: [String, Number],
  },

  data() {
    return {
      item: null,
      systemInfo: null,
      errorMessage: '',
    };
  },

  computed: {
    projectIdNum() {
      return parseInt(this.projectId, 10);
    },
    taskIdNum() {
      return parseInt(this.taskId, 10);
    },
  },

  async created() {
    try {
      const sys = await axios.get('/api/info').catch(() => null);
      this.systemInfo = sys ? sys.data : null;

      const res = await axios.get(`/api/project/${this.projectIdNum}/tasks/${this.taskIdNum}`);
      this.item = res.data;
    } catch (e) {
      const status = e && e.response && e.response.status;
      if (status === 401 || status === 403) {
        this.errorMessage = '認証に失敗しました。?access_token= に有効な Semaphore API トークンを指定してください。';
      } else if (status === 404) {
        this.errorMessage = `プロジェクト #${this.projectIdNum} にタスク #${this.taskIdNum} が見つかりません。`;
      } else {
        this.errorMessage = (e && e.message) || 'タスクの読み込みに失敗しました。';
      }
    }
  },
};
</script>
