package chat

/*
func (r *ChatRepository) Get(ctx context.Context, id int64) (model.Chat, error) {

	sqlStr, args, err := psql.Select().
		From(tableName).
		Columns(idColumn, createdAtColumn, updatedAtColumn).
		Where(sq.Eq{idColumn: id}).
		ToSql()

	if err != nil {

		return model.Chat{}, fmt.Errorf("failed to build get-chat query: %w", err)

	}

	q := db.Query{
		Name:     "chat_repository.get",
		QueryRow: sqlStr,
	}

	var chat repoModel.Chat
	err = r.db.DB().ScanOneContext(ctx, &chat, q, args...)

	if err != nil {
		return model.Chat{}, fmt.Errorf("could not getting data from chats table query: %w", err)

	}

	return converter.FromChatRepoToService(chat), nil
}
*/
