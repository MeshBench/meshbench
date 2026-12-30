// Is the model still telling the truth?
//
// The chain ADR-0015 describes: fetch what really happened, replay it here,
// compare. The calibration that comes out of it is the excess path loss term -
// the same one whose absence made links cross the Lomond ridge - so this is
// where a number to put in it comes from rather than a guess.
package study

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/study/validate"
	"github.com/MeshBench/meshbench/internal/world/provider"
)

// minValidateHours and maxValidateHours bound the window of observations a
// validation run asks a deployment for. A minute is the shortest window a
// public feed has anything in; a year is longer than any of them keeps.
const (
	minValidateHours = 1.0 / 60
	maxValidateHours = 24 * 365
)

func registerValidate(st *state.Store, s *session.Sim) {
	st.Handle("validate.fetch", func(w *state.World, p any) (any, error) {
		url, _ := session.StringField(p, "url")
		if url == "" && s.ImportURL() != "" {
			url = s.ImportURL()
		}
		if url == "" {
			return nil, fmt.Errorf("no source: set one with import.set_source")
		}
		url, err := session.WebAddress(url)
		if err != nil {
			return nil, err
		}
		// A day when nobody says otherwise, and a refusal when somebody says
		// something unusable. Zero, a negative and the string "twelve" all used
		// to come out as twenty-four, so the report said it had compared a
		// day's observations and the caller believed it had asked for one.
		hours, err := session.NamedNumInRange("validate.fetch", "hours", p, 24,
			minValidateHours, maxValidateHours)
		if err != nil {
			return nil, err
		}
		id := "validate"
		w.StartJob(state.Job{
			ID: id, What: "fetching observations", Total: 1})
		nodes := slices.Clone(s.Nodes())
		go func() {
			since := time.Now().Add(-time.Duration(hours) * time.Hour)
			out, err := session.FetchReceptions(context.Background(), url, since, nodes)
			if err != nil {
				_, _ = st.Do(context.Background(), "validate.failed", plain.Why(err))
				return
			}
			// Who missed what is extra: a source that cannot say still has
			// its receptions compared.
			listened, err := session.FetchListened(context.Background(), url, since, nodes)
			if err != nil {
				listened = nil
			}
			_, _ = st.Do(context.Background(), "validate.listened", listened)
			// Reported, not discarded: an error returned to a goroutine
			// nobody reads is a step that silently did not happen, and the
			// next thing to run then calibrates against nothing.
			if _, err := st.Do(context.Background(), "validate.compare", out); err != nil {
				_, _ = st.Do(context.Background(), "validate.failed", plain.Why(err))
			}
		}()
		return map[string]any{"fetching": true, "hours": hours}, nil
	})

	st.HandleInternal("validate.failed", func(w *state.World, p any) (any, error) {
		msg := session.SoleString(p)
		w.Jobs = session.FinishJob(w.Jobs, "validate")
		w.WarnOfNetwork("could not compare with the real network: " + msg)
		return nil, nil
	})

	st.HandleInternal("validate.listened", func(_ *state.World, p any) (any, error) {
		l, ok := p.([]validate.Listened)
		if !ok {
			return nil, session.WrongCallback("validate.listened")
		}
		s.SetListened(l)
		return nil, nil
	})

	st.HandleInternal("validate.compare", func(w *state.World, p any) (any, error) {
		recs, ok := p.([]provider.Reception)
		if !ok {
			return nil, session.WrongCallback("validate.compare")
		}
		w.Jobs = session.FinishJob(w.Jobs, "validate")
		if len(recs) == 0 {
			return nil, fmt.Errorf("no observations in that window")
		}
		obs := observedFrom(recs)
		w.Observed = obs
		res := s.ResidualsOf(obs, w.Links, w.Nodes)
		w.Residuals = res
		if res == nil || res.Matched == 0 {
			// The split is the diagnosis: names outside the scenario mean the
			// import does not cover the network observed; pairs with no link
			// mean the engine has not measured them yet. Their sum looking
			// like one number is how this failure went unexplained.
			detail := ""
			if res != nil {
				detail = fmt.Sprintf(": %d named a node this scenario does not have, "+
					"%d had no measured link between their pair - "+
					"import the region the observers cover, then let the links warm",
					res.OffScenario, res.NoLink)
			}
			return nil, fmt.Errorf(
				"none of the %d observations matched a pair in this scenario%s",
				len(recs), detail)
		}
		// The sign convention, stated: positive means the model predicted a
		// stronger signal than was heard, so the model is optimistic and the
		// excess loss term should go up.
		w.Say(fmt.Sprintf("%d observations matched (%d saturated, not voting), "+
			"median residual %+.1f dB (positive means the model is optimistic)",
			res.Matched, res.Censored, res.MedianDB))
		return map[string]any{
			"matched": res.Matched, "unmatched": res.Unmatched,
			"median_db": res.MedianDB, "iqr_db": res.IQRdB,
			// The suggestion is a total, not a delta. The links these
			// residuals were measured against already carried the current
			// excess loss, so the median is what *remains* on top of it -
			// suggesting the median alone would tell an operator to replace
			// 20 dB of measured clutter with 6 dB of leftover bias, and the
			// model would come out 14 dB more optimistic for having been
			// calibrated.
			"suggested_excess_loss_db": maxFloat(0, s.ExcessLossDB()+res.MedianDB),
		}, nil
	})

	st.Handle("validate.calibrate", func(w *state.World, p any) (any, error) {
		db, have := 0.0, false
		if w.Residuals != nil && w.Residuals.Matched > 0 {
			// On top of the current term, because that is what the residuals
			// measured: the links they were compared against already carried
			// s.ExcessLossDB(), so the median is the bias that term did not
			// cover. Setting the total *to* the median - which this once did -
			// silently discarded the existing calibration and made a
			// calibrated model more optimistic than an uncalibrated one.
			// Repeated fetch-then-calibrate rounds converge: each fit is of
			// what the previous round left over.
			db, have = maxFloat(0, s.ExcessLossDB()+w.Residuals.MedianDB), true
		}
		// A db that was given wins over the measurement. A db that was given and
		// cannot be read is refused: falling back to the residuals would apply
		// a number the caller never asked for, under a verb whose whole job is
		// to set that number deliberately.
		if v, asked, err := session.NumAsked("validate.calibrate", "db", p); err != nil {
			return nil, err
		} else if asked {
			db, have = v, true
		}
		// Refuse rather than default. Called with nothing measured this used
		// to apply 0 dB, which is not "no calibration" - it is the most
		// optimistic model there is, and it silently put back every link that
		// crosses a ridge.
		if !have {
			return nil, fmt.Errorf(
				"nothing has been measured yet: fetch observations first, or give a db")
		}
		if db < 0 {
			return nil, fmt.Errorf("excess loss is a loss: %.1f dB would add signal", db)
		}
		s.SetExcessLoss(db, true)
		w.ExcessLossDB, w.Calibrated = db, true
		// Spent: the term now carries it. Left standing, correcting twice
		// added the same difference twice. The new links bring the next one.
		w.Residuals = nil
		if len(s.Nodes()) > 0 {
			if err := s.Rebuild(w); err != nil {
				return nil, err
			}
			w.Links = nil
			s.Warm(st, len(s.Nodes()))
		}
		w.Say(fmt.Sprintf("excess path loss calibrated to %.1f dB; measuring links", db))
		return map[string]any{"db": db, "links": len(w.Links)}, nil
	})

	st.Handle("validate.uncalibrate", func(w *state.World, _ any) (any, error) {
		s.SetExcessLoss(session.DefaultExcessLossDB, false)
		w.ExcessLossDB, w.Calibrated = session.DefaultExcessLossDB, false
		w.Residuals = nil
		if len(s.Nodes()) > 0 {
			if err := s.Rebuild(w); err != nil {
				return nil, err
			}
			w.Links = nil
			s.Warm(st, len(s.Nodes()))
		}
		w.Say(fmt.Sprintf("excess path loss back to the %.1f dB default", float64(session.DefaultExcessLossDB)))
		return map[string]any{"db": session.DefaultExcessLossDB}, nil
	})
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// observedFrom turns provider receptions into the interface's own shape.
func observedFrom(recs []provider.Reception) []state.Observed {
	out := make([]state.Observed, 0, len(recs))
	for _, r := range recs {
		out = append(out, state.Observed{
			At: r.At, Receiver: r.Receiver, Origin: r.Origin,
			Transmitter: r.Transmitter,
			HopCount:    r.HopCount, HasSNR: r.HasSNR, SNRdB: r.SNRdB,
			PacketID: r.PacketID,
		})
	}
	return out
}
