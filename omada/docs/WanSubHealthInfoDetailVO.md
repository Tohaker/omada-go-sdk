# WanSubHealthInfoDetailVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AverageJitter** | Pointer to **int32** | Average jitter | [optional] 
**AverageLatency** | Pointer to **int32** | Average latency | [optional] 
**AverageMos** | Pointer to **float32** | Average mean opinion score | [optional] 
**AveragePktLoss** | Pointer to **float32** | Average packet loss | [optional] 
**Incidents** | Pointer to [**[]AnomalyBriefCountVO**](AnomalyBriefCountVO.md) | Incident information for this health dimension, null if no incidents | [optional] 
**PastJitter** | Pointer to [**[]TimeValueItemVO**](TimeValueItemVO.md) | List of jitter | [optional] 
**PastLatency** | Pointer to [**[]TimeValueItemVO**](TimeValueItemVO.md) | List of latency | [optional] 
**PastMos** | Pointer to [**[]TimeFloatValueItemVO**](TimeFloatValueItemVO.md) | List of mos | [optional] 
**PastPktLoss** | Pointer to [**[]TimeFloatValueItemVO**](TimeFloatValueItemVO.md) | List of packet loss | [optional] 
**SummaryScore** | Pointer to **int32** | Sub dimension health score | [optional] 
**Support** | Pointer to **bool** | Sub dimension support | [optional] 

## Methods

### NewWanSubHealthInfoDetailVO

`func NewWanSubHealthInfoDetailVO() *WanSubHealthInfoDetailVO`

NewWanSubHealthInfoDetailVO instantiates a new WanSubHealthInfoDetailVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWanSubHealthInfoDetailVOWithDefaults

`func NewWanSubHealthInfoDetailVOWithDefaults() *WanSubHealthInfoDetailVO`

NewWanSubHealthInfoDetailVOWithDefaults instantiates a new WanSubHealthInfoDetailVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAverageJitter

`func (o *WanSubHealthInfoDetailVO) GetAverageJitter() int32`

GetAverageJitter returns the AverageJitter field if non-nil, zero value otherwise.

### GetAverageJitterOk

`func (o *WanSubHealthInfoDetailVO) GetAverageJitterOk() (*int32, bool)`

GetAverageJitterOk returns a tuple with the AverageJitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAverageJitter

`func (o *WanSubHealthInfoDetailVO) SetAverageJitter(v int32)`

SetAverageJitter sets AverageJitter field to given value.

### HasAverageJitter

`func (o *WanSubHealthInfoDetailVO) HasAverageJitter() bool`

HasAverageJitter returns a boolean if a field has been set.

### GetAverageLatency

`func (o *WanSubHealthInfoDetailVO) GetAverageLatency() int32`

GetAverageLatency returns the AverageLatency field if non-nil, zero value otherwise.

### GetAverageLatencyOk

`func (o *WanSubHealthInfoDetailVO) GetAverageLatencyOk() (*int32, bool)`

GetAverageLatencyOk returns a tuple with the AverageLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAverageLatency

`func (o *WanSubHealthInfoDetailVO) SetAverageLatency(v int32)`

SetAverageLatency sets AverageLatency field to given value.

### HasAverageLatency

`func (o *WanSubHealthInfoDetailVO) HasAverageLatency() bool`

HasAverageLatency returns a boolean if a field has been set.

### GetAverageMos

`func (o *WanSubHealthInfoDetailVO) GetAverageMos() float32`

GetAverageMos returns the AverageMos field if non-nil, zero value otherwise.

### GetAverageMosOk

`func (o *WanSubHealthInfoDetailVO) GetAverageMosOk() (*float32, bool)`

GetAverageMosOk returns a tuple with the AverageMos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAverageMos

`func (o *WanSubHealthInfoDetailVO) SetAverageMos(v float32)`

SetAverageMos sets AverageMos field to given value.

### HasAverageMos

`func (o *WanSubHealthInfoDetailVO) HasAverageMos() bool`

HasAverageMos returns a boolean if a field has been set.

### GetAveragePktLoss

`func (o *WanSubHealthInfoDetailVO) GetAveragePktLoss() float32`

GetAveragePktLoss returns the AveragePktLoss field if non-nil, zero value otherwise.

### GetAveragePktLossOk

`func (o *WanSubHealthInfoDetailVO) GetAveragePktLossOk() (*float32, bool)`

GetAveragePktLossOk returns a tuple with the AveragePktLoss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAveragePktLoss

`func (o *WanSubHealthInfoDetailVO) SetAveragePktLoss(v float32)`

SetAveragePktLoss sets AveragePktLoss field to given value.

### HasAveragePktLoss

`func (o *WanSubHealthInfoDetailVO) HasAveragePktLoss() bool`

HasAveragePktLoss returns a boolean if a field has been set.

### GetIncidents

`func (o *WanSubHealthInfoDetailVO) GetIncidents() []AnomalyBriefCountVO`

GetIncidents returns the Incidents field if non-nil, zero value otherwise.

### GetIncidentsOk

`func (o *WanSubHealthInfoDetailVO) GetIncidentsOk() (*[]AnomalyBriefCountVO, bool)`

GetIncidentsOk returns a tuple with the Incidents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidents

`func (o *WanSubHealthInfoDetailVO) SetIncidents(v []AnomalyBriefCountVO)`

SetIncidents sets Incidents field to given value.

### HasIncidents

`func (o *WanSubHealthInfoDetailVO) HasIncidents() bool`

HasIncidents returns a boolean if a field has been set.

### GetPastJitter

`func (o *WanSubHealthInfoDetailVO) GetPastJitter() []TimeValueItemVO`

GetPastJitter returns the PastJitter field if non-nil, zero value otherwise.

### GetPastJitterOk

`func (o *WanSubHealthInfoDetailVO) GetPastJitterOk() (*[]TimeValueItemVO, bool)`

GetPastJitterOk returns a tuple with the PastJitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPastJitter

`func (o *WanSubHealthInfoDetailVO) SetPastJitter(v []TimeValueItemVO)`

SetPastJitter sets PastJitter field to given value.

### HasPastJitter

`func (o *WanSubHealthInfoDetailVO) HasPastJitter() bool`

HasPastJitter returns a boolean if a field has been set.

### GetPastLatency

`func (o *WanSubHealthInfoDetailVO) GetPastLatency() []TimeValueItemVO`

GetPastLatency returns the PastLatency field if non-nil, zero value otherwise.

### GetPastLatencyOk

`func (o *WanSubHealthInfoDetailVO) GetPastLatencyOk() (*[]TimeValueItemVO, bool)`

GetPastLatencyOk returns a tuple with the PastLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPastLatency

`func (o *WanSubHealthInfoDetailVO) SetPastLatency(v []TimeValueItemVO)`

SetPastLatency sets PastLatency field to given value.

### HasPastLatency

`func (o *WanSubHealthInfoDetailVO) HasPastLatency() bool`

HasPastLatency returns a boolean if a field has been set.

### GetPastMos

`func (o *WanSubHealthInfoDetailVO) GetPastMos() []TimeFloatValueItemVO`

GetPastMos returns the PastMos field if non-nil, zero value otherwise.

### GetPastMosOk

`func (o *WanSubHealthInfoDetailVO) GetPastMosOk() (*[]TimeFloatValueItemVO, bool)`

GetPastMosOk returns a tuple with the PastMos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPastMos

`func (o *WanSubHealthInfoDetailVO) SetPastMos(v []TimeFloatValueItemVO)`

SetPastMos sets PastMos field to given value.

### HasPastMos

`func (o *WanSubHealthInfoDetailVO) HasPastMos() bool`

HasPastMos returns a boolean if a field has been set.

### GetPastPktLoss

`func (o *WanSubHealthInfoDetailVO) GetPastPktLoss() []TimeFloatValueItemVO`

GetPastPktLoss returns the PastPktLoss field if non-nil, zero value otherwise.

### GetPastPktLossOk

`func (o *WanSubHealthInfoDetailVO) GetPastPktLossOk() (*[]TimeFloatValueItemVO, bool)`

GetPastPktLossOk returns a tuple with the PastPktLoss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPastPktLoss

`func (o *WanSubHealthInfoDetailVO) SetPastPktLoss(v []TimeFloatValueItemVO)`

SetPastPktLoss sets PastPktLoss field to given value.

### HasPastPktLoss

`func (o *WanSubHealthInfoDetailVO) HasPastPktLoss() bool`

HasPastPktLoss returns a boolean if a field has been set.

### GetSummaryScore

`func (o *WanSubHealthInfoDetailVO) GetSummaryScore() int32`

GetSummaryScore returns the SummaryScore field if non-nil, zero value otherwise.

### GetSummaryScoreOk

`func (o *WanSubHealthInfoDetailVO) GetSummaryScoreOk() (*int32, bool)`

GetSummaryScoreOk returns a tuple with the SummaryScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummaryScore

`func (o *WanSubHealthInfoDetailVO) SetSummaryScore(v int32)`

SetSummaryScore sets SummaryScore field to given value.

### HasSummaryScore

`func (o *WanSubHealthInfoDetailVO) HasSummaryScore() bool`

HasSummaryScore returns a boolean if a field has been set.

### GetSupport

`func (o *WanSubHealthInfoDetailVO) GetSupport() bool`

GetSupport returns the Support field if non-nil, zero value otherwise.

### GetSupportOk

`func (o *WanSubHealthInfoDetailVO) GetSupportOk() (*bool, bool)`

GetSupportOk returns a tuple with the Support field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupport

`func (o *WanSubHealthInfoDetailVO) SetSupport(v bool)`

SetSupport sets Support field to given value.

### HasSupport

`func (o *WanSubHealthInfoDetailVO) HasSupport() bool`

HasSupport returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


