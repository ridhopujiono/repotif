package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"repotif/internal/domain"
	"repotif/internal/repository/db"
	"repotif/internal/service"
)

// AdminRepository implements service.AdminRepository backed by PostgreSQL via sqlc.
type AdminRepository struct {
	q *db.Queries
}

// NewAdminRepository creates a new AdminRepository.
func NewAdminRepository(q *db.Queries) *AdminRepository {
	return &AdminRepository{q: q}
}

func (r *AdminRepository) ListProdi(ctx context.Context) ([]domain.Prodi, error) {
	rows, err := r.q.ListProdi(ctx)
	if err != nil {
		return nil, mapDBError("list prodi", err)
	}
	out := make([]domain.Prodi, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapDBProdi(row))
	}
	return out, nil
}

func (r *AdminRepository) CreateProdi(ctx context.Context, code, name string) (domain.Prodi, error) {
	row, err := r.q.CreateProdi(ctx, db.CreateProdiParams{Code: code, Name: name})
	if err != nil {
		return domain.Prodi{}, mapDBError("create prodi", err)
	}
	return mapDBProdi(row), nil
}

func (r *AdminRepository) UpdateProdi(ctx context.Context, id uuid.UUID, code, name string) (domain.Prodi, error) {
	row, err := r.q.UpdateProdi(ctx, db.UpdateProdiParams{ID: id, Code: code, Name: name})
	if err != nil {
		return domain.Prodi{}, mapDBError("update prodi", err)
	}
	return mapDBProdi(row), nil
}

func (r *AdminRepository) DeleteProdi(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q.DeleteProdi(ctx, id)
	if err != nil {
		return mapDBError("delete prodi", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AdminRepository) ListCourses(ctx context.Context, prodiID *uuid.UUID, semester *int16) ([]domain.Course, error) {
	var sem pgtype.Int2
	if semester != nil {
		sem = pgtype.Int2{Int16: *semester, Valid: true}
	}
	rows, err := r.q.ListCourses(ctx, db.ListCoursesParams{
		ProdiID:  toPgUUID(prodiID),
		Semester: sem,
	})
	if err != nil {
		return nil, mapDBError("list courses", err)
	}
	out := make([]domain.Course, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Course{
			ID:        row.ID,
			ProdiID:   row.ProdiID,
			ProdiCode: row.ProdiCode,
			ProdiName: row.ProdiName,
			Code:      row.Code,
			Name:      row.Name,
			Semester:  row.Semester,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

func (r *AdminRepository) CreateCourse(ctx context.Context, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error) {
	row, err := r.q.CreateCourse(ctx, db.CreateCourseParams{
		ProdiID:  prodiID,
		Code:     code,
		Name:     name,
		Semester: semester,
	})
	if err != nil {
		return domain.Course{}, mapDBError("create course", err)
	}
	return domain.Course{
		ID:        row.ID,
		ProdiID:   row.ProdiID,
		Code:      row.Code,
		Name:      row.Name,
		Semester:  row.Semester,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *AdminRepository) UpdateCourse(ctx context.Context, id, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error) {
	row, err := r.q.UpdateCourse(ctx, db.UpdateCourseParams{
		ID:       id,
		ProdiID:  prodiID,
		Code:     code,
		Name:     name,
		Semester: semester,
	})
	if err != nil {
		return domain.Course{}, mapDBError("update course", err)
	}
	return domain.Course{
		ID:        row.ID,
		ProdiID:   row.ProdiID,
		Code:      row.Code,
		Name:      row.Name,
		Semester:  row.Semester,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *AdminRepository) DeleteCourse(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q.DeleteCourse(ctx, id)
	if err != nil {
		return mapDBError("delete course", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AdminRepository) ListAnnouncements(ctx context.Context, isPublished *bool) ([]domain.Announcement, error) {
	var pub pgtype.Bool
	if isPublished != nil {
		pub = pgtype.Bool{Bool: *isPublished, Valid: true}
	}
	rows, err := r.q.ListAnnouncements(ctx, pub)
	if err != nil {
		return nil, mapDBError("list announcements", err)
	}
	out := make([]domain.Announcement, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Announcement{
			ID:          row.ID,
			Title:       row.Title,
			Content:     row.Content,
			IsPublished: row.IsPublished,
			CreatedBy:   row.CreatedBy,
			AuthorName:  row.AuthorName,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}
	return out, nil
}

func (r *AdminRepository) CreateAnnouncement(ctx context.Context, title, content string, isPublished bool, createdBy uuid.UUID) (domain.Announcement, error) {
	row, err := r.q.CreateAnnouncement(ctx, db.CreateAnnouncementParams{
		Title:       title,
		Content:     content,
		IsPublished: isPublished,
		CreatedBy:   createdBy,
	})
	if err != nil {
		return domain.Announcement{}, mapDBError("create announcement", err)
	}
	return mapDBAnnouncement(row), nil
}

func (r *AdminRepository) UpdateAnnouncement(ctx context.Context, id uuid.UUID, title, content string, isPublished bool) (domain.Announcement, error) {
	row, err := r.q.UpdateAnnouncement(ctx, db.UpdateAnnouncementParams{
		ID:          id,
		Title:       title,
		Content:     content,
		IsPublished: isPublished,
	})
	if err != nil {
		return domain.Announcement{}, mapDBError("update announcement", err)
	}
	return mapDBAnnouncement(row), nil
}

func (r *AdminRepository) DeleteAnnouncement(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q.DeleteAnnouncement(ctx, id)
	if err != nil {
		return mapDBError("delete announcement", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AdminRepository) ListUsers(ctx context.Context, filter service.ListUsersFilter) ([]domain.User, int64, error) {
	var roleArg db.NullUserRole
	if filter.Role != nil {
		roleArg = db.NullUserRole{
			UserRole: db.UserRole(*filter.Role),
			Valid:    true,
		}
	}

	var activeArg pgtype.Bool
	if filter.IsActive != nil {
		activeArg = pgtype.Bool{Bool: *filter.IsActive, Valid: true}
	}

	var qArg pgtype.Text
	if filter.Query != "" {
		qArg = pgtype.Text{String: filter.Query, Valid: true}
	}

	total, err := r.q.CountUsers(ctx, db.CountUsersParams{
		Role:     roleArg,
		IsActive: activeArg,
		Q:        qArg,
	})
	if err != nil {
		return nil, 0, mapDBError("count users", err)
	}

	limit := int32(filter.PerPage)           // #nosec G115 -- PerPage is clamped to 1..100
	offset := int32((filter.Page - 1) * filter.PerPage) // #nosec G115 -- bounded pagination

	rows, err := r.q.ListUsers(ctx, db.ListUsersParams{
		Limit:    limit,
		Offset:   offset,
		Role:     roleArg,
		IsActive: activeArg,
		Q:        qArg,
	})
	if err != nil {
		return nil, 0, mapDBError("list users", err)
	}

	out := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		var prodiName *string
		if row.ProdiName.Valid {
			s := row.ProdiName.String
			prodiName = &s
		}
		out = append(out, domain.User{
			ID:         row.ID,
			Name:       row.Name,
			Email:      row.Email,
			Identifier: row.Identifier,
			Role:       domain.Role(row.Role),
			ProdiID:    fromPgUUID(row.ProdiID),
			ProdiName:  prodiName,
			IsActive:   row.IsActive,
			CreatedAt:  row.CreatedAt,
			UpdatedAt:  row.UpdatedAt,
		})
	}

	return out, total, nil
}

func (r *AdminRepository) CreateUser(ctx context.Context, input service.CreateUserInput, passwordHash string) (domain.User, error) {
	row, err := r.q.CreateUser(ctx, db.CreateUserParams{
		Name:         input.Name,
		Email:        input.Email,
		Identifier:   input.Identifier,
		PasswordHash: passwordHash,
		Role:         db.UserRole(input.Role),
		ProdiID:      toPgUUID(input.ProdiID),
		IsActive:     input.IsActive,
	})
	if err != nil {
		return domain.User{}, mapDBError("create user", err)
	}
	return mapDBUser(row), nil
}

func (r *AdminRepository) UpdateUser(ctx context.Context, id uuid.UUID, input service.UpdateUserInput) (domain.User, error) {
	row, err := r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:         id,
		Name:       input.Name,
		Email:      input.Email,
		Identifier: input.Identifier,
		Role:       db.UserRole(input.Role),
		ProdiID:    toPgUUID(input.ProdiID),
	})
	if err != nil {
		return domain.User{}, mapDBError("update user", err)
	}
	return mapDBUser(row), nil
}

func (r *AdminRepository) UpdateUserStatus(ctx context.Context, id uuid.UUID, isActive bool) (domain.User, error) {
	row, err := r.q.UpdateUserStatus(ctx, db.UpdateUserStatusParams{
		ID:       id,
		IsActive: isActive,
	})
	if err != nil {
		return domain.User{}, mapDBError("update user status", err)
	}
	return mapDBUser(row), nil
}

func (r *AdminRepository) UpdateUserPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	_, err := r.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: passwordHash,
	})
	return mapDBError("update user password", err)
}

func (r *AdminRepository) RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	return mapDBError("revoke all user refresh tokens", r.q.RevokeAllUserRefreshTokens(ctx, userID))
}

func mapDBProdi(p db.Prodi) domain.Prodi {
	return domain.Prodi{
		ID:        p.ID,
		Code:      p.Code,
		Name:      p.Name,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func mapDBAnnouncement(a db.Announcement) domain.Announcement {
	return domain.Announcement{
		ID:          a.ID,
		Title:       a.Title,
		Content:     a.Content,
		IsPublished: a.IsPublished,
		CreatedBy:   a.CreatedBy,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}
