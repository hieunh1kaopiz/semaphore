<template>
  <div>
    <v-toolbar flat>
      <v-app-bar-nav-icon @click="showDrawer()" />
      <v-toolbar-title>{{ $t('dashboard') }}</v-toolbar-title>
      <v-spacer />
      <v-btn color="primary" class="mr-2" @click="openAddDialog">
        <v-icon left>mdi-plus</v-icon>Add Binding
      </v-btn>
      <v-btn icon :disabled="loading" @click="loadBindings">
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

      <v-alert v-else-if="error" type="error" text>{{ error }}</v-alert>

      <v-data-table
        v-else
        :headers="headers"
        :items="bindings"
        :hide-default-footer="bindings.length <= 10"
        :footer-props="{ itemsPerPageOptions: [10] }"
      >
        <template v-slot:item.stt="{ index }">{{ index + 1 }}</template>

        <template v-slot:item.description="{ item }">
          <span>{{ item.description || '—' }}</span>
        </template>

        <template v-slot:item.actions="{ item }">
          <v-btn icon small @click="openEditDialog(item)">
            <v-icon small>mdi-pencil</v-icon>
          </v-btn>
          <v-btn icon small color="error" @click="askDelete(item)">
            <v-icon small>mdi-delete</v-icon>
          </v-btn>
        </template>
      </v-data-table>
    </div>

    <!-- Add / Edit dialog -->
    <v-dialog v-model="formDialog" max-width="520" persistent>
      <v-card>
        <v-card-title>{{ editingId ? 'Edit Binding' : 'Add Binding' }}</v-card-title>
        <v-card-text class="pb-0">
          <v-form ref="form">
            <v-select
              v-model="form.user_id"
              :items="projectUsers"
              :item-text="u => `${u.name} (${u.username})`"
              item-value="id"
              label="User *"
              :disabled="!!editingId"
              :rules="[v => !!v || 'User is required']"
              outlined
              dense
            />
            <v-text-field
              v-model="form.allowed_host"
              label="Allowed Host *"
              hint="Host name (e.g., client_a) or '*' for all"
              persistent-hint
              :rules="[v => !!v || 'Allowed host is required']"
              outlined
              dense
              class="mt-3"
            />
            <v-textarea
              v-model="form.description"
              label="Description"
              rows="3"
              outlined
              class="mt-3"
            />
          </v-form>
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn text @click="closeDialog">Cancel</v-btn>
          <v-btn color="primary" :loading="saving" @click="saveBinding">
            {{ editingId ? 'Update' : 'Create' }}
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <!-- Delete confirm -->
    <YesNoDialog
      v-model="deleteDialog"
      title="Delete Binding"
      text="Are you sure you want to delete this host binding?"
      yes-button-title="Delete"
      @yes="deleteBinding"
    />

    <!-- Snackbar -->
    <v-snackbar v-model="snackbar.show" :color="snackbar.color" :timeout="3000" top>
      {{ snackbar.message }}
    </v-snackbar>
  </div>
</template>

<script>
import axios from 'axios';
import EventBus from '@/event-bus';
import DashboardMenu from '@/components/DashboardMenu.vue';
import YesNoDialog from '@/components/YesNoDialog.vue';
import PermissionsCheck from '@/components/PermissionsCheck';
import ProjectMixin from '@/components/ProjectMixin';
import { USER_PERMISSIONS } from '@/lib/constants';

export default {
  name: 'HostBindingTab',

  components: { DashboardMenu, YesNoDialog },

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
      bindings: [],
      projectUsers: [],
      formDialog: false,
      deleteDialog: false,
      saving: false,
      editingId: null,
      deletingItem: null,
      form: { user_id: null, allowed_host: '', description: '' },
      snackbar: { show: false, message: '', color: 'success' },
      USER_PERMISSIONS,
      headers: [
        {
          text: 'STT', value: 'stt', sortable: false, width: '60px',
        },
        { text: 'Name', value: 'name' },
        { text: 'Username', value: 'username' },
        { text: 'Email', value: 'email' },
        { text: 'Allowed Host', value: 'allowed_host' },
        { text: 'Description', value: 'description', sortable: false },
        {
          text: 'Actions', value: 'actions', sortable: false, align: 'end',
        },
      ],
    };
  },

  async mounted() {
    await Promise.all([this.loadBindings(), this.loadProjectUsers()]);
  },

  methods: {
    showDrawer() {
      EventBus.$emit('i-show-drawer');
    },

    async loadBindings() {
      this.loading = true;
      this.error = null;
      try {
        const resp = await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/ltu/host-bindings`,
          responseType: 'json',
        });
        this.bindings = (resp.data && resp.data.bindings) || [];
      } catch (e) {
        this.error = (e.response && e.response.data && e.response.data.error)
          ? e.response.data.error
          : e.message;
      } finally {
        this.loading = false;
      }
    },

    async loadProjectUsers() {
      try {
        const resp = await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/users`,
          responseType: 'json',
        });
        this.projectUsers = resp.data || [];
      } catch (_) { /* non-fatal */ }
    },

    openAddDialog() {
      this.editingId = null;
      this.form = { user_id: null, allowed_host: '', description: '' };
      this.formDialog = true;
      this.$nextTick(() => this.$refs.form && this.$refs.form.resetValidation());
    },

    openEditDialog(item) {
      this.editingId = item.id;
      this.form = {
        user_id: item.user_id,
        allowed_host: item.allowed_host,
        description: item.description || '',
      };
      this.formDialog = true;
      this.$nextTick(() => this.$refs.form && this.$refs.form.resetValidation());
    },

    closeDialog() {
      this.formDialog = false;
    },

    async saveBinding() {
      if (!this.$refs.form.validate()) return;
      this.saving = true;
      try {
        if (this.editingId) {
          await axios({
            method: 'put',
            url: `/api/project/${this.projectId}/ltu/host-bindings/${this.editingId}`,
            data: { allowed_host: this.form.allowed_host, description: this.form.description },
            responseType: 'json',
          });
        } else {
          await axios({
            method: 'post',
            url: `/api/project/${this.projectId}/ltu/host-bindings`,
            data: this.form,
            responseType: 'json',
          });
        }
        this.formDialog = false;
        this.notify('Binding saved successfully', 'success');
        await this.loadBindings();
      } catch (e) {
        const msg = (e.response && e.response.data && e.response.data.error)
          ? e.response.data.error : e.message;
        this.notify(msg, 'error');
      } finally {
        this.saving = false;
      }
    },

    askDelete(item) {
      this.deletingItem = item;
      this.deleteDialog = true;
    },

    async deleteBinding() {
      if (!this.deletingItem) return;
      try {
        await axios({
          method: 'delete',
          url: `/api/project/${this.projectId}/ltu/host-bindings/${this.deletingItem.id}`,
          responseType: 'json',
        });
        this.notify('Binding deleted', 'success');
        await this.loadBindings();
      } catch (e) {
        const msg = (e.response && e.response.data && e.response.data.error)
          ? e.response.data.error : e.message;
        this.notify(msg, 'error');
      } finally {
        this.deletingItem = null;
      }
    },

    notify(message, color = 'success') {
      this.snackbar = { show: true, message, color };
    },
  },
};
</script>
