create table `ltu_available_versions` (
  `id` integer primary key autoincrement,
  `project_id` int not null,
  `repository_id` int not null,
  `latest_tag` varchar(50) not null,
  `fetched_at` datetime not null,

  foreign key (`project_id`) references project(`id`) on delete cascade,
  foreign key (`repository_id`) references project__repository(`id`) on delete cascade,

  unique (`project_id`, `repository_id`)
);

create table `ltu_client_versions` (
  `id` integer primary key autoincrement,
  `project_id` int not null,
  `inventory_id` int not null,
  `host_name` varchar(100) not null,
  `current_tag` varchar(50) null,
  `updated_at` datetime not null,

  foreign key (`project_id`) references project(`id`) on delete cascade,
  foreign key (`inventory_id`) references project__inventory(`id`) on delete cascade,

  unique (`project_id`, `inventory_id`, `host_name`)
);
