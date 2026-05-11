create table `ltu_user_host_binding` (
  `id`           int          not null auto_increment primary key,
  `user_id`      int          not null,
  `project_id`   int          not null,
  `allowed_host` varchar(100) not null,
  `description`  varchar(255) default null,
  `created_at`   datetime     not null,
  `updated_at`   datetime     not null,

  foreign key (`user_id`)    references `user`(`id`)    on delete cascade,
  foreign key (`project_id`) references `project`(`id`) on delete cascade,

  unique key `uniq_user_project_host` (`user_id`, `project_id`, `allowed_host`),
  index `idx_user_project` (`user_id`, `project_id`)

) engine=InnoDB default charset=utf8mb4;
