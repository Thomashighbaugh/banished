package delete

import (
	"github.com/Thomashighbaugh/banished/pkg/actions"
	"github.com/Thomashighbaugh/banished/pkg/config"
	"github.com/sirupsen/logrus"
)

type DeleteAction struct {
	*actions.CommonAction
}

func New(logger *logrus.Entry, configuration config.Interface) (DeleteAction, error) {
	return DeleteAction{
		CommonAction: &actions.CommonAction{
			Logger:        logger,
			Configuration: configuration,
			ActionType:    "delete",
		},
	}, nil
}
