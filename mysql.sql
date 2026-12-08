

    create table chat(
        id int primary key auto_increment,
        type varchar(30) not null,
        content varchar(2000) not null,
        time datetime not null,
        name varchar(50) not null,
        count int not null,
        userid int not null
    );
     create table notes(
        id int auto_increment primary key,
        userid int,
        content text,
        title varchar(30),
        created_at  datetime default current_timestamp,
        updated_at  datetime default current_timestamp on update current_timestamp,
        embedding text 
     ) ;

     create table users(
        id int auto_increment primary key,
        username varchar(30) unique,
        password varchar(50),
        created_at datetime default current_timestamp,
        messagestartid int default -1
      );

      