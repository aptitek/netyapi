package netypareo

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
)

// ListSessionCahiers returns all saved cahier de textes entries for a teaching session.
func ListSessionCahiers(ctx context.Context, client *Client, sessionID int) ([]domain.CahierTexte, error) {
	if sessionID <= 0 {
		return nil, fmt.Errorf("codeSeance requis (recu %d)", sessionID)
	}
	teacherID, err := client.TeacherID(ctx)
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"codeSeance":    {strconv.Itoa(sessionID)},
		"typeRessource": {strconv.Itoa(domain.TypePersonnel)},
		"codeRessource": {strconv.Itoa(teacherID)},
	}
	resp, err := postFormAJAX(ctx, client, "/index.php/planning/seance/cahier-de-textes/", form)
	if err != nil {
		return nil, err
	}
	return ParseSessionCahiers(resp.Body, sessionID)
}

// ResolveCahierRef fills in CahierID automatically when omitted and the session has a single cahier.
func ResolveCahierRef(ctx context.Context, client *Client, ref domain.CahierRef) (domain.CahierRef, error) {
	if ref.SessionID <= 0 {
		return domain.CahierRef{}, fmt.Errorf("session_id requis (recu %d)", ref.SessionID)
	}
	if ref.CahierID > 0 {
		return ref, nil
	}
	cahiers, err := ListSessionCahiers(ctx, client, ref.SessionID)
	if err != nil {
		return domain.CahierRef{}, err
	}
	if len(cahiers) == 0 {
		return domain.CahierRef{}, fmt.Errorf("aucun cahier de textes trouve pour la seance #%d", ref.SessionID)
	}
	if len(cahiers) > 1 {
		return domain.CahierRef{}, fmt.Errorf(
			"plusieurs cahiers de textes trouves pour la seance #%d (%s): specifiez cahier_id",
			ref.SessionID, formatCahierIDs(cahiers),
		)
	}
	return domain.CahierRef{SessionID: ref.SessionID, CahierID: cahiers[0].CahierID}, nil
}

func formatCahierIDs(cahiers []domain.CahierTexte) string {
	ids := make([]string, 0, len(cahiers))
	for _, c := range cahiers {
		ids = append(ids, fmt.Sprintf("#%d", c.CahierID))
	}
	return strings.Join(ids, ", ")
}
