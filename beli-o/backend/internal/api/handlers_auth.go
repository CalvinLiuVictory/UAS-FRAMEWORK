package api

import (
	"net/http"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/promotion"
)

type meDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (s *Server) profile(userID string) (meDTO, error) {
	p, err := s.app.C.Auth.ProfileOf(userID)
	if err != nil {
		return meDTO{}, err
	}
	return meDTO{p.ID, p.Name, p.Email, string(p.Role)}, nil
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("name", in.Name, 1, 80)
	v.email("email", in.Email)
	v.str("password", in.Password, 8, 128)
	v.oneOf("role", in.Role, "BUYER", "SELLER")
	if err := v.done(); err != nil {
		return err
	}
	reg, err := s.app.Register(in.Name, in.Email, in.Password, authentication.Role(in.Role))
	if err != nil {
		return err
	}
	out := map[string]any{"id": reg.User, "email": reg.Email}
	if s.cfg.ExposeVerificationToken {
		out["verificationToken"] = reg.VerificationToken
	}
	created(w, out)
	return nil
}

func (s *Server) verify(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token string `json:"token"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("token", in.Token, 1, 200)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.VerifyEmail(in.Token); err != nil {
		return err
	}
	noContent(w)
	return nil
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("email", in.Email, 1, 254)
	v.str("password", in.Password, 1, 128)
	if err := v.done(); err != nil {
		return err
	}
	token, err := s.app.C.Auth.Login(in.Email, in.Password)
	if err != nil {
		return err
	}
	user, err := s.app.UserOf(token)
	if err != nil {
		return err
	}
	me, err := s.profile(user)
	if err != nil {
		return err
	}
	s.setSession(w, token)
	ok(w, me)
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.app.C.Auth.Logout(sessionOf(r)); err != nil {
		return err
	}
	s.clearSession(w)
	noContent(w)
	return nil
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	me, err := s.profile(userOf(r))
	if err != nil {
		return err
	}
	ok(w, me)
	return nil
}

func (s *Server) deleteAccount(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Password string `json:"password"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("password", in.Password, 1, 128)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.DeleteAccount(sessionOf(r), in.Password); err != nil {
		return err
	}
	s.clearSession(w)
	noContent(w)
	return nil
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("name", in.Name, 1, 80)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.C.Auth.UpdateProfile(userOf(r), in.Name); err != nil {
		return err
	}
	me, err := s.profile(userOf(r))
	if err != nil {
		return err
	}
	ok(w, me)
	return nil
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("currentPassword", in.CurrentPassword, 1, 128)
	v.str("newPassword", in.NewPassword, 8, 128)
	if err := v.done(); err != nil {
		return err
	}
	if err := s.app.C.Auth.ChangePassword(userOf(r), in.CurrentPassword, in.NewPassword); err != nil {
		return err
	}
	noContent(w)
	return nil
}

type preferencesDTO struct {
	PersonalizationEnabled     bool   `json:"personalizationEnabled"`
	PromoNotificationFrequency string `json:"promoNotificationFrequency"`
}

func (s *Server) getPreferences(w http.ResponseWriter, r *http.Request) error {
	p, err := s.app.C.Promotion.GetPreferences(userOf(r))
	if err != nil {
		return err
	}
	ok(w, preferencesDTO{p.PersonalizationEnabled, string(p.PromoNotificationFrequency)})
	return nil
}

func (s *Server) setPreferences(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		PersonalizationEnabled     *bool   `json:"personalizationEnabled"`
		PromoNotificationFrequency *string `json:"promoNotificationFrequency"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	if in.PersonalizationEnabled == nil && in.PromoNotificationFrequency == nil {
		v.add("body", "minimal satu field harus diisi")
	}
	if in.PromoNotificationFrequency != nil {
		v.oneOf("promoNotificationFrequency", *in.PromoNotificationFrequency, "OFF", "WEEKLY", "EVERY_PROMO")
	}
	if err := v.done(); err != nil {
		return err
	}
	user := userOf(r)
	if in.PersonalizationEnabled != nil {
		if err := s.app.C.Promotion.SetPersonalization(user, *in.PersonalizationEnabled); err != nil {
			return err
		}
	}
	if in.PromoNotificationFrequency != nil {
		if err := s.app.C.Promotion.SetNotificationFrequency(user, promotion.Frequency(*in.PromoNotificationFrequency)); err != nil {
			return err
		}
	}
	return s.getPreferences(w, r)
}
