package chat

/*
func (r *ChatRepository) Store(ctx context.Context, users *desc.ChatInfo) (int64, error) {

	sqlStr, args, err := psql.Insert(tableName).
		Columns(idColumn).
		Values(sq.Expr("DEFAULT")).
		Suffix("RETURNING ID").
		ToSql()

	q := db.Query{
		Name:     "chat_repository.store",
		QueryRow: sqlStr,
	}

	var id int64
	err = r.db.DB().ScanOneContext(ctx, &id, q, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to insert chat: %w", err)
	}

	return id, nil
}
*/
