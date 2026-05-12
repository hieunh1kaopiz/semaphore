<template xmlns:v-slot="http://www.w3.org/1999/XSL/Transform">
  <div class="pb-3">
    <v-row>
      <v-col cols="12" md="6">
        <v-card
          v-if="template"
          :color="$vuetify.theme.dark ? '#212121' : 'white'"
          style="background: #8585850f"
        >
          <v-card-title>{{ i18n.templateInfo }}</v-card-title>
          <v-card-text>
            <v-simple-table class="TaskDetails__table">
              <template v-slot:default>
                <tbody>
                <tr>
                  <td><b>{{ i18n.app }}</b></td>
                  <td>{{ getAppTitle(template.app) }}</td>
                </tr>
                <tr>
                  <td><b>{{ i18n.template }}</b></td>
                  <td>
                    <RouterLink :to="`/project/${projectId}/templates/${template.id}`">
                      {{ template.name }}
                    </RouterLink>
                  </td>
                </tr>
                </tbody>
              </template>
            </v-simple-table>
          </v-card-text>
        </v-card>
      </v-col>

      <v-col cols="12" md="6">
        <v-card
          v-if="item.commit_hash"
          :color="$vuetify.theme.dark ? '#212121' : 'white'"
          style="background: #8585850f"
        >
          <v-card-title>{{ i18n.commitInfo }}</v-card-title>

          <v-card-text>
            <v-simple-table class="TaskDetails__table">
              <template v-slot:default>
                <tbody>
                <tr v-if="!japaneseLabels">
                  <td><b>{{ i18n.message }}</b></td>
                  <td>{{ item.commit_message }}</td>
                </tr>
                <tr>
                  <td><b>{{ i18n.hash }}</b></td>
                  <td>{{ item.commit_hash }}</td>
                </tr>
                </tbody>
              </template>
            </v-simple-table>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>

    <v-row>
      <v-col cols="12" md="6">
        <v-card
          :color="$vuetify.theme.dark ? '#212121' : 'white'"
          style="background: #8585850f"
          class="mb-5"
        >
          <v-card-title>{{ i18n.runningInfo }}</v-card-title>
          <v-card-text>
            <v-simple-table class="pa-0 TaskDetails__table">
              <template v-slot:default>
                <tbody>
                <tr>
                  <td><b>{{ i18n.message }}</b></td>
                  <td>{{ item.message || '—' }}</td>
                </tr>
                <tr v-if="item.user_id != null">
                  <td><b>{{ japaneseLabels ? '実行者' : $t('author') }}</b></td>
                  <td>{{ user?.name || '—' }}</td>
                </tr>
                <tr v-else-if="item.integration_id != null">
                  <td><b>{{ japaneseLabels ? '連携ID' : $t('integration') }}</b></td>
                  <td>{{ item.integration_id }}</td>
                </tr>
                <tr v-else-if="item.schedule_id != null">
                  <td><b>{{ japaneseLabels ? 'スケジュールID' : $t('schedule') }}</b></td>
                  <td>{{ item.schedule_id }}</td>
                </tr>
                <tr>
                  <td><b>{{ japaneseLabels ? '作成日時' : $t('created') }}</b></td>
                  <td>{{ item.created | formatDate }}</td>
                </tr>
                <tr>
                  <td><b>{{ japaneseLabels ? '開始日時' : $t('started') }}</b></td>
                  <td>{{ item.start | formatDate }}</td>
                </tr>
                <tr>
                  <td><b>{{ japaneseLabels ? '終了日時' : $t('end') }}</b></td>
                  <td>{{ item.end | formatDate }}</td>
                </tr>
                <tr>
                  <td><b>{{ japaneseLabels ? '実行時間' : $t('duration') }}</b></td>
                  <td>{{ [item.start, item.end] | formatMilliseconds }}</td>
                </tr>
                </tbody>
              </template>
            </v-simple-table>
          </v-card-text>
        </v-card>
      </v-col>
      <v-col cols="12" md="6">
        <v-card
          v-if="item?.params"
          :color="$vuetify.theme.dark ? '#212121' : 'white'"
          style="background: #8585850f"
          class="mb-5"
        >
          <v-card-title>{{ i18n.taskParams }}</v-card-title>
          <v-card-text>
            <v-simple-table class="pa-0 TaskDetails__table">
              <template v-slot:default>
                <tbody>
                <tr>
                  <td><b>{{ i18n.branch }}</b></td>
                  <td>
                    {{ item.get_branch || '—' }}
                  </td>
                </tr>
                <tr>
                  <td><b>{{ i18n.limit }}</b></td>
                  <td>
                    <span v-if="Array.isArray(item.params.limit) && item.params.limit.length > 0">
                      {{ item.params.limit.join(', ') }}</span>
                    <span v-else>{{ i18n.no }}</span>
                  </td>
                </tr>
                <tr>
                  <td><b>{{ i18n.debug }}</b></td>
                  <td>
                    {{ yesNo(item.params.debug) }}
                  </td>
                </tr>
                <tr>
                  <td><b>{{ i18n.debugLevel }}</b></td>
                  <td>{{ item.params.debug_level || '—' }}</td>
                </tr>
                <tr>
                  <td><b>{{ i18n.diff }}</b> <code>--diff</code></td>
                  <td>{{ yesNo(item.params.diff) }}</td>
                </tr>
                <tr>
                  <td><b>{{ i18n.dryRun }}</b> <code>--check</code></td>
                  <td>{{ yesNo(item.params.dry_run) }}</td>
                </tr>
                <tr>
                  <td><b>{{ i18n.environment }}</b></td>
                  <td>
                    {{ !item.environment || item.environment === '{}' ? '—' : item.environment }}
                  </td>
                </tr>
                </tbody>
              </template>
            </v-simple-table>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>
  </div>
</template>

<style lang="scss">
.TaskDetails__table {
  background-color: transparent !important;
  .v-data-table__wrapper {
    padding-left: 0 !important;
    padding-right: 0 !important;
  }
}

</style>

<script>

import ProjectMixin from '@/components/ProjectMixin';
import AppsMixin from '@/components/AppsMixin';

export default {
  props: {
    item: Object,
    user: Object,
    projectId: Number,
    japaneseLabels: {
      type: Boolean,
      default: false,
    },
  },

  mixins: [ProjectMixin, AppsMixin],

  data() {
    return {
      template: null,
    };
  },

  watch: {
    async item() {
      if (this.item?.template_id !== this.template?.id) {
        await this.loadData();
      }
    },
  },

  computed: {
    i18n() {
      if (!this.japaneseLabels) {
        return {
          templateInfo: 'Template info',
          app: 'App',
          template: 'Template',
          commitInfo: 'Commit info',
          message: 'Message',
          hash: 'Hash',
          runningInfo: 'Running info',
          taskParams: 'Task parameters',
          branch: 'Branch',
          limit: 'Limit',
          debug: 'Debug',
          debugLevel: 'Debug level',
          diff: 'Diff',
          dryRun: 'Dry run',
          environment: 'Environment',
          yes: 'Yes',
          no: 'No',
        };
      }

      return {
        templateInfo: 'テンプレート情報',
        app: 'アプリ',
        template: 'テンプレート',
        commitInfo: 'コミット情報',
        message: 'メッセージ',
        hash: 'ハッシュ',
        runningInfo: '実行情報',
        taskParams: 'タスクパラメータ',
        branch: 'ブランチ',
        limit: '対象ホスト制限',
        debug: 'デバッグ',
        debugLevel: 'デバッグレベル',
        diff: '差分表示',
        dryRun: 'ドライラン',
        environment: '環境変数',
        yes: 'はい',
        no: 'いいえ',
      };
    },
  },

  async created() {
    await this.loadData();
  },

  methods: {
    yesNo(v) {
      return v ? this.i18n.yes : this.i18n.no;
    },

    async loadData() {
      this.template = await this.loadProjectResource('templates', this.item.template_id);
    },
  },
};
</script>
