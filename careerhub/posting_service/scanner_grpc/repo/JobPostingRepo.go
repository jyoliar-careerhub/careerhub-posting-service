package repo

import (
	"context"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/domain/jobposting"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type JobPostingRepo interface {
	GetJobPostings(ctx context.Context, isScanComplete bool) (<-chan *jobposting.JobPostingInfo, <-chan error, error)
	AddRequiredSkills(ctx context.Context, jobPostingId jobposting.JobPostingId, requiredSkills []jobposting.RequiredSkill) error
}

type JobPostingRepoImpl struct {
	col *mongo.Collection
}

func NewJobPostingRepo(db *mongo.Database) JobPostingRepo {
	col := db.Collection((&jobposting.JobPostingInfo{}).Collection())
	return &JobPostingRepoImpl{col: col}
}

func (r *JobPostingRepoImpl) GetJobPostings(ctx context.Context, isScanComplete bool) (<-chan *jobposting.JobPostingInfo, <-chan error, error) {
	cursor, err := r.col.Find(ctx, bson.M{jobposting.IsScanCompleteField: isScanComplete})
	if err != nil {
		return nil, nil, err
	}

	jobPostingInfoChan := make(chan *jobposting.JobPostingInfo)
	errChan := make(chan error)
	go func() {
		defer close(jobPostingInfoChan)
		defer close(errChan)
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var jobPostingInfo jobposting.JobPostingInfo
			if err := cursor.Decode(&jobPostingInfo); err != nil {
				errChan <- err
				return
			}
			jobPostingInfoChan <- &jobPostingInfo
		}
	}()

	return jobPostingInfoChan, errChan, nil
}

func (r *JobPostingRepoImpl) AddRequiredSkills(ctx context.Context, jobPostingId jobposting.JobPostingId, requiredSkills []jobposting.RequiredSkill) error {
	_, err := r.col.UpdateOne(ctx, bson.M{jobposting.SiteField: jobPostingId.Site, jobposting.PostingIdField: jobPostingId.PostingId}, bson.M{"$set": bson.M{jobposting.IsScanCompleteField: true}, "$addToSet": bson.M{jobposting.RequiredSkillField: bson.M{"$each": requiredSkills}}})
	return err
}
