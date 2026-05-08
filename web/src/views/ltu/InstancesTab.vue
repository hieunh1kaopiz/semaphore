<template>
  <div>
    <v-toolbar flat>
      <v-app-bar-nav-icon @click="showDrawer()"></v-app-bar-nav-icon>
      <v-toolbar-title>{{ $t('dashboard') }}</v-toolbar-title>
      <v-spacer />
      <span v-if="lastUpdatedLabel" class="text-caption grey--text mr-2">
        {{ lastUpdatedLabel }}
      </span>
      <v-btn icon :disabled="loading" @click="loadClients(false)">
        <v-icon>mdi-refresh</v-icon>
      </v-btn>
    </v-toolbar>

    <DashboardMenu
      :project-id="projectId"
      :project-type="projectType"
      :can-update-project="can(USER_PERMISSIONS.updateProject)"
    />

    <div
      class="mt-4"
      style="max-width: calc(var(--breakpoint-lg) - var(--nav-drawer-width)); margin: auto;"
    >
      <v-skeleton-loader v-if="loading" type="table" />

      <v-alert v-else-if="error" type="error" text>
        {{ error }}
      </v-alert>

      <v-data-table
        v-else
        :headers="headers"
        :items="items"
        :hide-default-footer="items.length <= 10"
        :footer-props="{ itemsPerPageOptions: [10] }"
        class="InstancesTable"
      >
        <template v-slot:item.stt="{ index }">
          {{ index + 1 }}
        </template>

        <template v-slot:item.current_tag="{ item }">
          <span v-if="item.current_tag">{{ item.current_tag }}</span>
          <span v-else>&mdash;</span>
        </template>

        <template v-slot:item.available_tag="{ item }">
          <span v-if="!item.update_available">
            {{ item.available_tag || '—' }}
          </span>
          <v-chip
            v-else
            color="amber"
            small
            label
            class="font-weight-medium"
          >
            {{ item.available_tag }}
            <v-icon right x-small>mdi-alert-circle</v-icon>
          </v-chip>
        </template>
      </v-data-table>
    </div>
  </div>
</template>

<script>
import axios from 'axios';
import EventBus from '@/event-bus';
import DashboardMenu from '@/components/DashboardMenu.vue';
import PermissionsCheck from '@/components/PermissionsCheck';
import ProjectMixin from '@/components/ProjectMixin';
import { USER_PERMISSIONS } from '@/lib/constants';

export default {
  name: 'InstancesTab',

  components: { DashboardMenu },

  mixins: [PermissionsCheck, ProjectMixin],

  props: {
    projectType: String,
    userRole: String,
    user: Object,
  },

  data() {
    return {
      loading: false,
      error: null,
      items: [],
      pollingInterval: null,
      tickInterval: null,
      lastUpdatedAt: null,
      secondsSinceUpdate: null,
      USER_PERMISSIONS,
      headers: [
        {
          text: 'STT', value: 'stt', sortable: false, width: '60px',
        },
        { text: 'Instance', value: 'host_name' },
        { text: 'Current Version', value: 'current_tag' },
        {
          text: 'Update Available', value: 'available_tag', sortable: false,
        },
      ],
    };
  },

  computed: {
    lastUpdatedLabel() {
      if (this.secondsSinceUpdate === null) return '';
      if (this.secondsSinceUpdate < 5) return 'Last updated: just now';
      return `Last updated: ${this.secondsSinceUpdate}s ago`;
    },
  },

  async mounted() {
    await this.loadClients(false);
    this.startPolling();
    this.startTick();
    document.addEventListener('visibilitychange', this.handleVisibilityChange);
  },

  beforeDestroy() {
    this.stopPolling();
    this.stopTick();
    document.removeEventListener('visibilitychange', this.handleVisibilityChange);
  },

  methods: {
    showDrawer() {
      EventBus.$emit('i-show-drawer');
    },

    async loadClients(silent = false) {
      if (!silent) this.loading = true;
      this.error = null;
      try {
        const resp = await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/clients`,
          responseType: 'json',
        });
        this.items = resp.data || [];
        this.lastUpdatedAt = Date.now();
        this.secondsSinceUpdate = 0;
      } catch (e) {
        this.error = (e.response && e.response.data && e.response.data.error)
          ? e.response.data.error
          : e.message;
      } finally {
        this.loading = false;
      }
    },

    startPolling() {
      this.pollingInterval = setInterval(() => this.loadClients(true), 30000);
    },

    stopPolling() {
      if (this.pollingInterval) {
        clearInterval(this.pollingInterval);
        this.pollingInterval = null;
      }
    },

    startTick() {
      this.tickInterval = setInterval(() => {
        if (this.lastUpdatedAt !== null) {
          this.secondsSinceUpdate = Math.floor((Date.now() - this.lastUpdatedAt) / 1000);
        }
      }, 1000);
    },

    stopTick() {
      if (this.tickInterval) {
        clearInterval(this.tickInterval);
        this.tickInterval = null;
      }
    },

    handleVisibilityChange() {
      if (document.hidden) {
        this.stopPolling();
      } else {
        this.loadClients(true);
        this.startPolling();
      }
    },
  },
};
</script>

<style scoped>
.InstancesTable td {
  height: 52px;
}
</style>
