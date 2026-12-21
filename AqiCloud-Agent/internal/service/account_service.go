package service

import (
	"context"
	"errors"
	"mime/multipart"
	"strings"
	"time"

	"github.com/aqi/AqiCloud-Agent/internal/config"
	"github.com/aqi/AqiCloud-Agent/internal/model"
	"github.com/aqi/AqiCloud-Agent/internal/util"
	"gorm.io/gorm"
)

type AccountService struct{}

func NewAccountService() *AccountService {
	return &AccountService{}
}

func (s *AccountService) Register(ctx context.Context, req *model.AccountRegisterReq) error {
	db := config.GetDB()
	cfg := config.GetConfig()

	// 校验用户名和密码必填
	if req.Phone == "" && req.Username == "" {
		return errors.New("用户名不能为空")
	}
	if req.Password == "" {
		return errors.New("密码不能为空")
	}

	var exists int64
	if req.Phone != "" {
		db.Model(&model.Account{}).Where("phone = ? AND del = 0", req.Phone).Count(&exists)
	}
	if exists > 0 {
		return errors.New("账号已存在")
	}
	if req.Username != "" {
		db.Model(&model.Account{}).Where("username = ? AND del = 0", req.Username).Count(&exists)
	}
	if exists > 0 {
		return errors.New("账号已存在")
	}

	id := util.NextID()
	account := model.Account{
		ID:        id,
		Username:  req.Username,
		Password:  util.MD5Password(req.Password),
		Phone:     req.Phone,
		AvatarURL: req.AvatarURL,
		Role:      "COMMON",
		Del:       false,
	}
	now := time.Now()
	account.GmtCreate = now
	account.GmtModified = now

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&account).Error; err != nil {
			return err
		}

		// 创建默认存储空间
		storage := model.Storage{
			ID:        util.NextID(),
			AccountID: id,
			UsedSize:  0,
			TotalSize: cfg.DefaultStorageSize,
		}
		storage.GmtCreate = now
		storage.GmtModified = now
		if err := tx.Create(&storage).Error; err != nil {
			return err
		}

		// 创建根文件夹
		rootFile := model.AccountFile{
			ID:        util.NextID(),
			AccountID: id,
			IsDir:     1,
			ParentID:  cfg.RootParentID,
			FileName:  cfg.RootFolderName,
			Del:       false,
		}
		rootFile.GmtCreate = now
		rootFile.GmtModified = now
		return tx.Create(&rootFile).Error
	})
}

func (s *AccountService) Login(ctx context.Context, req *model.AccountLoginReq) (string, error) {
	db := config.GetDB()

	if req.Phone == "" && req.Username == "" {
		return "", errors.New("请输入用户名或手机号")
	}

	var account model.Account
	query := db.WithContext(ctx).Where("password = ? AND del = ?", util.MD5Password(req.Password), false)
	if req.Phone != "" {
		query = query.Where("phone = ?", req.Phone)
	} else {
		query = query.Where("username = ?", req.Username)
	}

	err := query.First(&account).Error
	if err == gorm.ErrRecordNotFound {
		return "", errors.New("用户名或密码错误")
	}
	if err != nil {
		return "", err
	}
	if model.NormalizeRole(account.Role) == model.RoleBanned {
		return "", errors.New("账号已被封禁")
	}

	return util.GenerateLoginToken(account.ID, account.Username), nil
}

func (s *AccountService) UploadAvatar(ctx context.Context, file *multipart.FileHeader, accountID int64) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	url, err := getStoreEngine().UploadAvatar(ctx, src, file.Filename)
	if err != nil {
		return "", err
	}

	db := config.GetDB()
	if err := db.WithContext(ctx).Model(&model.Account{}).
		Where("id = ?", accountID).
		Update("avatar_url", url).Error; err != nil {
		return "", err
	}

	return url, nil
}

func (s *AccountService) UploadAvatarFile(ctx context.Context, file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	return getStoreEngine().UploadAvatar(ctx, src, file.Filename)
}

func (s *AccountService) GetAccountDetail(ctx context.Context, accountID int64) (*model.AccountDTO, error) {
	db := config.GetDB()

	var account model.Account
	if err := db.WithContext(ctx).Where("id = ? AND del = 0", accountID).First(&account).Error; err != nil {
		return nil, err
	}

	var storage model.Storage
	db.WithContext(ctx).Where("account_id = ?", accountID).First(&storage)

	var rootFolder model.AccountFile
	db.WithContext(ctx).Where("account_id = ? AND is_dir = 1 AND parent_id = 0 AND del = 0", accountID).
		Order("id ASC").First(&rootFolder)

	dto := &model.AccountDTO{
		ID:           account.ID,
		Username:     account.Username,
		AvatarURL:    account.AvatarURL,
		Phone:        account.Phone,
		Email:        account.Email,
		Role:         model.NormalizeRole(account.Role),
		Del:          account.Del,
		GmtCreate:    account.GmtCreate.Format("2006-01-02 15:04:05"),
		GmtModified:  account.GmtModified.Format("2006-01-02 15:04:05"),
		CreateTime:   account.GmtCreate.Format("2006-01-02 15:04:05"),
		UpdateTime:   account.GmtModified.Format("2006-01-02 15:04:05"),
		RootFileID:   rootFolder.ID,
		RootFileName: rootFolder.FileName,
	}
	if storage.ID != 0 {
		dto.Capacity = storage.TotalSize
		dto.Storage = &model.StorageDTO{
			ID:          storage.ID,
			AccountID:   storage.AccountID,
			UsedSize:    storage.UsedSize,
			TotalSize:   storage.TotalSize,
			GmtCreate:   storage.GmtCreate.Format("2006-01-02 15:04:05"),
			GmtModified: storage.GmtModified.Format("2006-01-02 15:04:05"),
		}
	}

	return dto, nil
}

// IsAdmin 判断账号是否为管理员
func (s *AccountService) IsAdmin(ctx context.Context, accountID int64) (bool, error) {
	db := config.GetDB()
	var account model.Account
	if err := db.WithContext(ctx).Where("id = ? AND del = 0", accountID).First(&account).Error; err != nil {
		return false, err
	}
	return model.NormalizeRole(account.Role) == model.RoleAdmin, nil
}

// ListAccounts 管理员分页查询用户列表
func (s *AccountService) ListAccounts(ctx context.Context, req *model.UserQueryReq) (*model.UserListResult, error) {
	db := config.GetDB()

	current := req.Current
	if current < 1 {
		current = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	buildQuery := func() *gorm.DB {
		q := db.WithContext(ctx).Model(&model.Account{}).Where("del = 0")
		if int64(req.UserID) != 0 {
			q = q.Where("id = ?", int64(req.UserID))
		}
		if username := strings.TrimSpace(req.Username); username != "" {
			q = q.Where("username LIKE ?", "%"+username+"%")
		}
		if req.Role != nil {
			if roleStr, ok := model.RoleToDB(*req.Role); ok {
				q = q.Where("role = ?", roleStr)
			}
		}
		return q
	}

	var total int64
	if err := buildQuery().Count(&total).Error; err != nil {
		return nil, err
	}

	var accounts []model.Account
	if err := buildQuery().
		Order("gmt_create DESC, id DESC").
		Offset((current - 1) * pageSize).
		Limit(pageSize).
		Find(&accounts).Error; err != nil {
		return nil, err
	}

	storageMap := make(map[int64]model.Storage, len(accounts))
	if len(accounts) > 0 {
		ids := make([]int64, 0, len(accounts))
		for _, a := range accounts {
			ids = append(ids, a.ID)
		}
		var storages []model.Storage
		if err := db.WithContext(ctx).Where("account_id IN ?", ids).Find(&storages).Error; err == nil {
			for _, st := range storages {
				storageMap[st.AccountID] = st
			}
		}
	}

	records := make([]*model.UserAdminDTO, 0, len(accounts))
	for _, a := range accounts {
		dto := &model.UserAdminDTO{
			ID:         a.ID,
			Username:   a.Username,
			AvatarURL:  a.AvatarURL,
			Phone:      a.Phone,
			Email:      a.Email,
			Role:       model.NormalizeRole(a.Role),
			CreateTime: a.GmtCreate.Format("2006-01-02 15:04:05"),
			UpdateTime: a.GmtModified.Format("2006-01-02 15:04:05"),
		}
		if st, ok := storageMap[a.ID]; ok {
			dto.Capacity = st.TotalSize
			dto.Storage = &model.StorageDTO{
				ID:          st.ID,
				AccountID:   st.AccountID,
				UsedSize:    st.UsedSize,
				TotalSize:   st.TotalSize,
				GmtCreate:   st.GmtCreate.Format("2006-01-02 15:04:05"),
				GmtModified: st.GmtModified.Format("2006-01-02 15:04:05"),
			}
		}
		records = append(records, dto)
	}

	return &model.UserListResult{
		Records:  records,
		Total:    total,
		Current:  current,
		PageSize: pageSize,
	}, nil
}

// AdminUpdateAccount 管理员更新用户信息与容量
func (s *AccountService) AdminUpdateAccount(ctx context.Context, operatorID int64, req *model.UserUpdateReq) error {
	db := config.GetDB()

	operator, err := s.IsAdmin(ctx, operatorID)
	if err != nil || !operator {
		return errors.New("需要管理员权限")
	}

	targetID := int64(req.UserID)
	if targetID == 0 {
		return errors.New("用户ID不能为空")
	}

	var target model.Account
	if err := db.WithContext(ctx).Where("id = ? AND del = 0", targetID).First(&target).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return err
	}

	updates := map[string]interface{}{}
	if req.Username != nil {
		username := strings.TrimSpace(*req.Username)
		if username == "" {
			return errors.New("用户名不能为空")
		}
		updates["username"] = username
	}
	if req.AvatarURL != nil {
		updates["avatar_url"] = strings.TrimSpace(*req.AvatarURL)
	}
	if req.Email != nil {
		updates["email"] = strings.TrimSpace(*req.Email)
	}
	if req.Role != nil {
		roleStr, ok := model.RoleToDB(*req.Role)
		if !ok {
			return errors.New("无效的角色")
		}
		if targetID == operatorID && *req.Role != model.RoleAdmin {
			return errors.New("不能修改自己的管理员角色")
		}
		updates["role"] = roleStr
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return errors.New("容量必须大于0")
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&model.Account{}).
				Where("id = ? AND del = 0", targetID).
				Updates(updates).Error; err != nil {
				return err
			}
		}

		if req.Capacity != nil {
			var storage model.Storage
			err := tx.Where("account_id = ?", targetID).First(&storage).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				now := time.Now()
				storage = model.Storage{
					ID:          util.NextID(),
					AccountID:   targetID,
					UsedSize:    0,
					TotalSize:   *req.Capacity,
					GmtCreate:   now,
					GmtModified: now,
				}
				return tx.Create(&storage).Error
			}
			if err != nil {
				return err
			}
			if storage.UsedSize > *req.Capacity {
				return errors.New("容量不能小于已使用空间")
			}
			if err := tx.Model(&model.Storage{}).
				Where("id = ?", storage.ID).
				Update("total_size", *req.Capacity).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *AccountService) UpdateAccount(ctx context.Context, accountID int64, req *model.AccountUpdateReq) error {
	db := config.GetDB()
	updates := map[string]interface{}{}
	if req.Username != "" {
		updates["username"] = req.Username
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = req.AvatarURL
	}
	if len(updates) == 0 {
		return nil
	}
	return db.WithContext(ctx).Model(&model.Account{}).
		Where("id = ?", accountID).Updates(updates).Error
}
